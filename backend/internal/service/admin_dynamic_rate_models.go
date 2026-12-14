package service

import (
	"context"
	"maps"
	"slices"
	"strings"
)

// GetGroupDynamicRateModelCandidates lists billing targets. /v1/models uses
// the opposite side of the same mappings and must keep its public aliases.
func (s *adminServiceImpl) GetGroupDynamicRateModelCandidates(ctx context.Context, id string) ([]string, error) {
	group, err := s.groupRepo.GetByIDLite(ctx, id)
	if err != nil {
		return nil, err
	}
	models := make(map[string]struct{})
	add := func(model string) {
		if model = strings.TrimSpace(model); model != "" && !strings.Contains(model, "*") {
			models[model] = struct{}{}
		}
	}
	for _, model := range defaultModelsListCandidateIDs(group.Platform) {
		add(model)
	}
	for _, model := range group.ModelsListConfig.Models {
		add(model)
	}
	for model := range group.ModelRouting {
		add(model)
	}
	for _, price := range group.ModelPricing {
		for _, model := range price.Models {
			add(model)
		}
	}
	// Remove sources before adding targets so a target is never mapped twice
	// within one layer, including when a wildcard also covers its own target.
	for model := range models {
		if _, mapped := group.ResolveForwardedModel(model); mapped {
			delete(models, model)
		}
	}
	for _, target := range group.ModelForwarding {
		add(target)
	}
	if group.Platform == PlatformComposite && s.compositeRouteRepo != nil {
		routes, err := s.compositeRouteRepo.ListByGroup(ctx, id, false)
		if err != nil {
			return nil, err
		}
		for _, route := range routes {
			if route.UpstreamModel == "" {
				continue
			}
			for model := range models {
				if model == route.PublicModel || (route.MatchType == CompositeRouteMatchPrefix && strings.HasPrefix(model, route.PublicModel)) {
					delete(models, model)
				}
			}
		}
		for _, route := range routes {
			add(route.UpstreamModel)
		}
	}
	if channels, ok := s.channelCacheInvalidator.(interface {
		GetChannelForGroup(context.Context, string) (*Channel, error)
	}); ok {
		channel, err := channels.GetChannelForGroup(ctx, id)
		if err != nil {
			return nil, err
		}
		if channel != nil {
			cache := newEmptyChannelCache()
			expandMappingToCache(cache, channel, id, group.Platform)
			for model := range models {
				if lookupMappingAcrossPlatforms(cache, id, group.Platform, strings.ToLower(model)) != "" {
					delete(models, model)
				}
			}
			for _, platform := range matchingPlatforms(group.Platform) {
				for _, target := range channel.ModelMapping[platform] {
					add(target)
				}
			}
		}
	}
	if s.accountRepo != nil {
		accounts, err := s.accountRepo.ListSchedulableByGroupID(ctx, id)
		if err != nil {
			return nil, err
		}
		targets := make(map[string]struct{})
		collect := func(mapping map[string]string) {
			for source, target := range mapping {
				if prefix, wildcard := strings.CutSuffix(source, "*"); wildcard {
					for model := range models {
						if strings.HasPrefix(model, prefix) {
							delete(models, model)
						}
					}
				} else {
					delete(models, source)
				}
				targets[target] = struct{}{}
			}
		}
		for i := range accounts {
			acc := &accounts[i]
			if acc.Platform != group.Platform &&
				(group.Platform != PlatformComposite || !isConcreteRequestPlatform(acc.Platform)) {
				continue
			}
			if !acc.IsOpenAIPassthroughEnabled() {
				collect(acc.GetModelMapping())
			}
			if acc.IsOpenAI() {
				collect(stringMappingFromRaw(acc.Credentials["model_forwarding"]))
				for _, target := range acc.GetCompactModelMapping() {
					targets[target] = struct{}{}
				}
			}
		}
		for target := range targets {
			add(target)
		}
	}
	return slices.Sorted(maps.Keys(models)), nil
}
