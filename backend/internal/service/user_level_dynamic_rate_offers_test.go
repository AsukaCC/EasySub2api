//go:build unit

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type offerLevelRepo struct {
	spend float64
	used  map[DynamicRateUsageKey]float64
}

func (r *offerLevelRepo) GetRollingSpend(context.Context, string, time.Time, time.Time) (float64, error) {
	return r.spend, nil
}

func (r *offerLevelRepo) GetRollingSpendBatch(_ context.Context, userIDs []string, _, _ time.Time) (map[string]float64, error) {
	out := make(map[string]float64, len(userIDs))
	for _, id := range userIDs {
		out[id] = r.spend
	}
	return out, nil
}

func (r *offerLevelRepo) GetDynamicRateUsage(_ context.Context, _, _ string, keys []DynamicRateUsageKey) (map[DynamicRateUsageKey]float64, error) {
	out := make(map[DynamicRateUsageKey]float64, len(keys))
	for _, key := range keys {
		out[key] = r.used[key]
	}
	return out, nil
}

func (r *offerLevelRepo) GetSharedDynamicRateUsage(context.Context, string, []DynamicRateUsageKey) (map[DynamicRateUsageKey]float64, error) {
	return map[DynamicRateUsageKey]float64{}, nil
}

type offerGroupRepo struct {
	GroupRepository
	group *Group
}

func (r *offerGroupRepo) GetByIDLite(context.Context, string) (*Group, error) {
	return r.group, nil
}

func (r *offerGroupRepo) ListActive(context.Context) ([]Group, error) {
	if r.group == nil {
		return nil, nil
	}
	return []Group{*r.group}, nil
}

func offerWindowRule(start, end time.Time) GroupDynamicRateRule {
	return GroupDynamicRateRule{
		ID:                  "rule-1",
		Name:                "weekend",
		Enabled:             true,
		StartAt:             start.Format(time.RFC3339Nano),
		EndAt:               end.Format(time.RFC3339Nano),
		DiscountCoefficient: 0.8,
	}
}

func offerTestGroup(rule GroupDynamicRateRule) *Group {
	return &Group{
		ID:               "group-1",
		Name:             "VIP",
		RateMultiplier:   1,
		Status:           StatusActive,
		DynamicRateRules: []GroupDynamicRateRule{rule},
	}
}

func newOfferService(group *Group, repo *offerLevelRepo, withRules bool) *UserLevelService {
	svc := NewUserLevelService(repo, nil, &offerGroupRepo{group: group}, nil, nil)
	_ = withRules
	svc.rulesRepo = &singleLevelAssignments{assigned: []UserLevelRule{{ID: "default", WindowDays: 7, Enabled: true,
		Tiers: []UserLevelTier{{ID: "base", SortOrder: 0, MinSpend: 0}}}}}
	return svc
}

func TestListActiveDynamicRateOffersIncludesSpendThreshold(t *testing.T) {
	now := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	rule := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	rule.ActivationSpend = 100
	svc := newOfferService(offerTestGroup(rule), &offerLevelRepo{}, true)

	offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user-1", []string{"group-1"}, now)
	require.NoError(t, err)
	require.Len(t, offers, 1)
	require.Equal(t, "below_threshold", offers[0].Status)
	require.Equal(t, 100.0, offers[0].ActivationSpend)
	require.Zero(t, offers[0].Usage7d)
}

func TestListActiveDynamicRateOffersEmptyWhenOutsideWindow(t *testing.T) {
	now := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		start time.Time
		end   time.Time
	}{
		{name: "not started", start: now.Add(time.Hour), end: now.Add(2 * time.Hour)},
		{name: "expired", start: now.Add(-2 * time.Hour), end: now.Add(-time.Hour)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := newOfferService(offerTestGroup(offerWindowRule(test.start, test.end)), &offerLevelRepo{}, false)
			offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user-1", []string{"group-1"}, now)
			require.NoError(t, err)
			require.Empty(t, offers)
		})
	}
}

func TestListActiveDynamicRateOffersIncludesExhaustedQuota(t *testing.T) {
	now := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	rule := offerWindowRule(start, now.Add(time.Hour))
	rule.PersonalQuotaAmount = 10
	svc := newOfferService(offerTestGroup(rule), &offerLevelRepo{
		used: map[DynamicRateUsageKey]float64{
			{RuleID: rule.ID, QuotaKey: start.Format(time.RFC3339Nano)}: 10,
		},
	}, false)

	offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user-1", []string{"group-1"}, now)
	require.NoError(t, err)
	require.Len(t, offers, 1)
	require.Equal(t, "quota_exhausted", offers[0].Status)
	require.Equal(t, 10.0, offers[0].PersonalQuotaAmount)
	require.Equal(t, 10.0, offers[0].PersonalUsedAmount)
}

func TestListActiveDynamicRateOffersReturnsSelectedWindow(t *testing.T) {
	now := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	end := now.Add(2 * time.Hour)
	rule := offerWindowRule(start, end)
	rule.ActivationSpend = 50
	svc := newOfferService(offerTestGroup(rule), &offerLevelRepo{spend: 80}, true)

	offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user-1", []string{"group-1"}, now)
	require.NoError(t, err)
	require.Len(t, offers, 1)
	require.Equal(t, "participating", offers[0].Status)
	require.Equal(t, "group-1", offers[0].GroupID)
	require.Equal(t, "VIP", offers[0].GroupName)
	require.Equal(t, "rule-1", offers[0].RuleID)
	require.InDelta(t, 0.8, offers[0].DiscountCoefficient, 1e-12)
	require.Equal(t, "weekend", offers[0].RuleName)
	require.True(t, offers[0].StartAt.Equal(start.UTC()))
	require.True(t, offers[0].EndAt.Equal(end.UTC()))
}

type offerGroupsRepo struct {
	GroupRepository
	groups map[string]*Group
}

func (r *offerGroupsRepo) GetByIDLite(_ context.Context, id string) (*Group, error) {
	return r.groups[id], nil
}

func (r *offerGroupsRepo) ListActive(context.Context) ([]Group, error) {
	groups := make([]Group, 0, len(r.groups))
	for _, group := range r.groups {
		groups = append(groups, *group)
	}
	return groups, nil
}

func TestListActiveDynamicRateOffersIncludesDiscountForEveryGroup(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	rule := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	groups := &offerGroupsRepo{groups: make(map[string]*Group)}
	for id, coefficient := range map[string]float64{"group-1": .5, "group-2": .85, "no-discount": 1} {
		copy := rule
		copy.DiscountCoefficient = coefficient
		group := offerTestGroup(copy)
		group.ID = id
		groups.groups[id] = group
	}
	// Overlapping windows select the best discount; never emit duplicate groups.
	other := rule
	other.ID = "less-discount"
	other.DiscountCoefficient = .9
	groups.groups["group-1"].DynamicRateRules = append(groups.groups["group-1"].DynamicRateRules, other)
	svc := newOfferService(nil, &offerLevelRepo{}, true)
	svc.groupRepo = groups
	offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user", []string{"group-1", "group-2", "no-discount", "group-1"}, now)
	require.NoError(t, err)
	require.Len(t, offers, 2)
	byGroup := make(map[string]float64)
	for _, offer := range offers {
		byGroup[offer.GroupID] = offer.DiscountCoefficient
	}
	require.Equal(t, map[string]float64{"group-1": .5, "group-2": .85}, byGroup)
}

func TestListActiveDynamicRateOffersHiddenWithoutGroupAccess(t *testing.T) {
	now := time.Now()
	for _, subscription := range []bool{false, true} {
		group := offerTestGroup(offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour)))
		if subscription {
			group.SubscriptionType = "subscription"
		}
		svc := newOfferService(group, &offerLevelRepo{}, true)
		for _, ids := range [][]string{nil, {"unrelated-group"}} {
			offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user", ids, now)
			require.NoError(t, err)
			require.Empty(t, offers)
		}
	}
}

func TestListActiveDynamicRateOffersVisibleWithoutLevelConfiguration(t *testing.T) {
	now := time.Now()
	group := offerTestGroup(offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour)))
	svc := newOfferService(group, &offerLevelRepo{spend: 25}, true)
	svc.rulesRepo = &singleLevelAssignments{}
	offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user", []string{group.ID}, now)
	require.NoError(t, err)
	require.Len(t, offers, 1)
	require.Equal(t, "level_required", offers[0].Status)
	require.Equal(t, 25.0, offers[0].Usage7d)
}

type offerSubscriptionRepo struct {
	UserSubscriptionRepository
	sub *UserSubscription
	err error
}

func (r *offerSubscriptionRepo) GetActiveByUserIDAndGroupID(context.Context, string, string) (*UserSubscription, error) {
	return r.sub, r.err
}

func TestListActiveDynamicRateOffersSubscriptionConditions(t *testing.T) {
	now := time.Now()
	for _, test := range []struct {
		name   string
		sub    *UserSubscription
		err    error
		status string
	}{
		{name: "missing", err: ErrSubscriptionNotFound, status: "hidden"},
		{name: "expired", sub: &UserSubscription{Status: SubscriptionStatusActive, ExpiresAt: now.Add(-time.Hour)}, status: "hidden"},
		{name: "active", sub: &UserSubscription{Status: SubscriptionStatusActive, ExpiresAt: now.Add(time.Hour)}, status: "participating"},
		{name: "quota exceeded", sub: &UserSubscription{Status: SubscriptionStatusActive, ExpiresAt: now.Add(time.Hour), DailyUsageUSD: 11}, status: "subscription_limited"},
		{name: "repository error", err: errors.New("unavailable")},
	} {
		t.Run(test.name, func(t *testing.T) {
			group := offerTestGroup(offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour)))
			group.SubscriptionType = "subscription"
			group.DailyLimitUSD = userLevelFloatPtr(10)
			svc := newOfferService(group, &offerLevelRepo{}, true)
			svc.subRepo = &offerSubscriptionRepo{sub: test.sub, err: test.err}
			offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user", []string{group.ID}, now)
			if test.status == "hidden" {
				require.NoError(t, err)
				require.Empty(t, offers)
				return
			}
			if test.status == "" {
				require.ErrorIs(t, err, test.err)
				require.Empty(t, offers)
				return
			}
			require.NoError(t, err)
			require.Len(t, offers, 1)
			require.Equal(t, test.status, offers[0].Status)
		})
	}
}

func TestListActiveDynamicRateOffersSelectionMatchesBilling(t *testing.T) {
	now := time.Now()
	rule := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	rule.ActivationSpend = 100
	group := offerTestGroup(rule)
	better := rule
	better.ID = "better"
	better.ActivationSpend = 200
	better.DiscountCoefficient = .5
	group.DynamicRateRules = append(group.DynamicRateRules, better)
	for _, spend := range []float64{99, 100, 199, 200} {
		svc := newOfferService(group, &offerLevelRepo{spend: spend}, true)
		offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user", []string{group.ID}, now)
		require.NoError(t, err)
		require.Len(t, offers, 1)
		plan, err := svc.ResolvePlan(context.Background(), "user", group, now)
		require.NoError(t, err)
		if spend < 100 {
			require.Equal(t, "below_threshold", offers[0].Status)
			require.Empty(t, plan.SelectedDynamicRuleID)
		} else {
			require.Equal(t, "participating", offers[0].Status)
			require.Equal(t, plan.SelectedDynamicRuleID, offers[0].RuleID)
		}
	}
}

func TestListActiveDynamicRateOffersExcludesDisabledAndInvalidRules(t *testing.T) {
	now := time.Now()
	for _, mutate := range []func(*Group){
		func(g *Group) { g.Status = "inactive" },
		func(g *Group) { g.DynamicRateRules[0].Enabled = false },
		func(g *Group) { g.DynamicRateRules[0].StartAt = "invalid" },
		func(g *Group) { g.DynamicRateRules[0].DiscountCoefficient = 1 },
		func(g *Group) { g.DynamicRateRules[0].DiscountCoefficient = .001 },
	} {
		group := offerTestGroup(offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour)))
		mutate(group)
		svc := newOfferService(group, &offerLevelRepo{}, true)
		offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user", []string{group.ID}, now)
		require.NoError(t, err)
		require.Empty(t, offers)
	}
}

func TestDynamicRateUserMultiplierPlanAndSettlement(t *testing.T) {
	now := time.Now()
	rule := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	group := offerTestGroup(rule)
	group.RateMultiplier = .2
	svc := newOfferService(group, &offerLevelRepo{}, true)
	svc.rulesRepo.(*singleLevelAssignments).assigned[0].Tiers[0].DefaultMultiplier = userLevelFloatPtr(.75)
	for _, stack := range []bool{false, true} {
		group.DynamicRateRules[0].ApplyUserMultiplier = stack
		plan, err := svc.ResolvePlan(context.Background(), "user", group, now)
		require.NoError(t, err)
		expected := .16
		if stack {
			expected = .12
		}
		require.InDelta(t, expected, plan.EffectiveMultiplier, 1e-12)
		require.InDelta(t, .15, plan.NonDynamicMultiplier, 1e-12)
		cmd := buildUsageBillingCommand("request", nil, &postUsageBillingParams{RatePlan: &plan, Cost: &CostBreakdown{TotalCost: 10, ActualCost: 1.5}, User: &User{ID: "user"}, APIKey: &APIKey{ID: "key"}, Account: &Account{ID: "account"}})
		require.NotNil(t, cmd.DynamicRatePlan)
		require.InDelta(t, .15, cmd.DynamicRatePlan.FallbackMultiplier, 1e-12)
		if stack {
			require.Nil(t, cmd.DynamicRatePlan.DynamicBaseMultiplier)
		} else {
			require.Equal(t, .2, *cmd.DynamicRatePlan.DynamicBaseMultiplier)
		}
	}
	other := rule
	other.ID = "lower-coefficient"
	other.DiscountCoefficient = .7
	group.DynamicRateRules = append(group.DynamicRateRules, other)
	offers, err := svc.ListActiveDynamicRateOffers(context.Background(), "user", []string{group.ID}, now)
	require.NoError(t, err)
	require.Len(t, offers, 1)
	require.True(t, offers[0].ApplyUserMultiplier)
	plan, err := svc.ResolvePlan(context.Background(), "user", group, now)
	require.NoError(t, err)
	require.Equal(t, rule.ID, plan.SelectedDynamicRuleID)
	require.Equal(t, plan.SelectedDynamicRuleID, offers[0].RuleID)
}

func TestDynamicRateModelScope(t *testing.T) {
	ctx, now := context.Background(), time.Now()
	base := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	base.DiscountCoefficient = .3
	group := offerTestGroup(base)
	model := base
	model.ID, model.Model, model.DiscountCoefficient, model.PersonalQuotaAmount = "specific", "model-a", .6, 10
	other := model
	other.ID, other.Model, other.DiscountCoefficient = "other", "model-b", .2
	overlap := model
	overlap.ID, overlap.DiscountCoefficient = "overlap", .7
	group.DynamicRateRules = append(group.DynamicRateRules, other, model, overlap)
	repo := &offerLevelRepo{}
	svc := newOfferService(group, repo, true)
	ids := []string{group.ID}
	for _, tc := range []struct {
		model, id string
		rate      float64
	}{
		{"", base.ID, .3}, {"model-a", model.ID, .6}, {"model-b", other.ID, .2}, {"model-a-mini", base.ID, .3},
	} {
		ranked, err := svc.rankGroupsForModel(ctx, "user", ids, now, "", tc.model)
		require.NoError(t, err)
		require.Len(t, ranked, 1)
		plan := ranked[0].Plan
		require.Equal(t, tc.id, plan.SelectedDynamicRuleID)
		require.InDelta(t, tc.rate, plan.EffectiveMultiplier, 1e-12)
		cmd := buildUsageBillingCommand("request", nil, &postUsageBillingParams{RatePlan: &plan, Cost: &CostBreakdown{TotalCost: 10, ActualCost: 10}, User: &User{ID: "user"}, APIKey: &APIKey{ID: "key"}, Account: &Account{ID: "account"}})
		require.NotNil(t, cmd.DynamicRatePlan)
		require.Len(t, cmd.DynamicRatePlan.Rules, 1)
		require.Equal(t, tc.id, cmd.DynamicRatePlan.Rules[0].RuleID)
		require.Equal(t, model.ID, plan.forMappedModel("model-a").SelectedDynamicRuleID)
		require.Equal(t, tc.id, plan.SelectedDynamicRuleID)
	}
	offers, err := svc.ListActiveDynamicRateOffers(ctx, "user", ids, now)
	require.NoError(t, err)
	require.Len(t, offers, 3)
	require.Empty(t, offers[0].Model)
	require.Equal(t, model.ID, offers[1].RuleID)
	require.Equal(t, model.Model, offers[1].Model)
	require.Equal(t, other.ID, offers[2].RuleID)
	_, _, key, _ := parseDynamicRateWindow(model)
	repo.used = map[DynamicRateUsageKey]float64{{RuleID: model.ID, QuotaKey: key}: 10}
	group.DynamicRateRules = []GroupDynamicRateRule{base, model, other}
	plan, err := svc.ResolvePlan(ctx, "user", group, now)
	require.NoError(t, err)
	require.Equal(t, base.ID, plan.forMappedModel(model.Model).SelectedDynamicRuleID)
	group.DynamicRateRules = []GroupDynamicRateRule{other}
	plan, err = svc.ResolvePlan(ctx, "user", group, now)
	require.NoError(t, err)
	require.Empty(t, plan.forMappedModel(model.Model).DynamicCandidates)
	require.Equal(t, 1.0, plan.forMappedModel(model.Model).EffectiveMultiplier)
	require.Equal(t, other.ID, plan.forMappedModel(other.Model).SelectedDynamicRuleID)
}

func TestDynamicRateModelAliasAndTurnSwitch(t *testing.T) {
	now := time.Now()
	rule := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	rule.Model = "upstream"
	group := offerTestGroup(rule)
	group.Platform, group.Hydrated = PlatformOpenAI, true
	levels := newOfferService(group, &offerLevelRepo{}, true)
	ctx := WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{Matched: true, PublicModel: "public/alias", UpstreamModel: rule.Model})
	group.ModelForwarding = map[string]string{"group-alias": rule.Model}
	for _, model := range []string{"upstream", "public/alias", "group-alias"} {
		ranked, err := levels.rankGroupsForModel(ctx, "user", []string{group.ID}, now, PlatformOpenAI, model)
		require.NoError(t, err)
		require.Len(t, ranked, 1)
		require.Equal(t, rule.ID, ranked[0].Plan.SelectedDynamicRuleID)
	}
	svc := &OpenAIGatewayService{userLevelService: levels}
	key := &APIKey{UserID: "user", Group: group}
	account := &Account{Platform: PlatformOpenAI, Credentials: map[string]any{
		"model_mapping": map[string]any{"channel-model": rule.Model},
	}}
	_, first, _, err := svc.RefreshWSTurnBilling(ctx, key, &AccountSelectionResult{Account: account}, "channel-model")
	require.NoError(t, err)
	_, second, _, err := svc.RefreshWSTurnBilling(ctx, key, first, "different")
	require.NoError(t, err)
	require.Empty(t, second.RatePlan.SelectedDynamicRuleID)
	require.Equal(t, rule.ID, first.RatePlan.SelectedDynamicRuleID)
}

func TestDynamicRateRecordUsageMatchesFinalMappedModel(t *testing.T) {
	now := time.Now()
	target := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	target.Model, target.PersonalQuotaAmount = "gpt-5.6-sol", 100
	alias := target
	alias.ID, alias.Model, alias.DiscountCoefficient = "old-alias-rule", "client-alias", .2
	group := offerTestGroup(target)
	group.Platform, group.Hydrated = PlatformOpenAI, true
	group.DynamicRateRules = append(group.DynamicRateRules, alias)
	group.ModelForwarding = map[string]string{"group-alias": target.Model}
	levels := newOfferService(group, &offerLevelRepo{}, true)
	plan, err := levels.ResolvePlan(context.Background(), "user", group, now)
	require.NoError(t, err)
	selected := plan.forMappedModel(alias.Model)
	require.Equal(t, alias.ID, selected.SelectedDynamicRuleID)
	_, _, quotaKey, _ := parseDynamicRateWindow(target)
	for _, tc := range []struct{ name, original, channel, model, upstream string }{
		{"direct", target.Model, target.Model, target.Model, target.Model},
		{"mapped", alias.Model, "intermediate", "intermediate", target.Model},
		{"channel fallback", alias.Model, target.Model, alias.Model, ""},
		{"group fallback", "group-alias", "", "group-alias", ""},
		{"account fallback", alias.Model, alias.Model, alias.Model, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logs := &openAIRecordUsageLogRepoStub{}
			bills := &openAIRecordUsageBillingRepoStub{result: &UsageBillingApplyResult{Applied: true}}
			svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, bills, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
			account := &Account{ID: "account", Platform: PlatformOpenAI, Credentials: map[string]any{"model_mapping": map[string]any{alias.Model: target.Model}}}
			if tc.upstream != "" {
				account.Credentials["model_mapping"].(map[string]any)[target.Model] = "never-map-twice"
			}
			err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
				Result:             &OpenAIForwardResult{RequestID: "request", Model: tc.model, UpstreamModel: tc.upstream, BillingModel: target.Model, Usage: OpenAIUsage{InputTokens: 1000, OutputTokens: 100}, Duration: time.Second},
				ChannelUsageFields: ChannelUsageFields{OriginalModel: tc.original, ChannelMappedModel: tc.channel},
				User:               &User{ID: "user"}, APIKey: &APIKey{ID: "key", GroupID: &group.ID, Group: group}, Account: account,
				Selection: &AccountSelectionResult{RatePlan: selected, BillingGroup: group},
			})
			require.NoError(t, err)
			require.NotNil(t, logs.lastLog)
			require.Equal(t, tc.original, logs.lastLog.RequestedModel)
			require.NotNil(t, bills.lastCmd)
			require.NotNil(t, bills.lastCmd.DynamicRatePlan, "total cost %v, command %+v", logs.lastLog.TotalCost, bills.lastCmd)
			require.Len(t, bills.lastCmd.DynamicRatePlan.Rules, 1)
			rule := bills.lastCmd.DynamicRatePlan.Rules[0]
			require.Equal(t, target.ID, rule.RuleID)
			require.Equal(t, quotaKey, rule.QuotaKey)
			require.Equal(t, target.DiscountCoefficient, rule.DiscountCoefficient)
			require.Equal(t, alias.ID, selected.SelectedDynamicRuleID)
		})
	}
}

func TestDynamicRateGenericGatewayMatchesMappedModel(t *testing.T) {
	now := time.Now()
	base := offerWindowRule(now.Add(-time.Hour), now.Add(time.Hour))
	target := base
	target.ID, target.Model, target.DiscountCoefficient = "target", "claude-sonnet-4", .6
	group := offerTestGroup(base)
	group.Platform, group.Hydrated = PlatformAnthropic, true
	group.DynamicRateRules = append(group.DynamicRateRules, target)
	logs := &openAIRecordUsageLogRepoStub{}
	bills := &openAIRecordUsageBillingRepoStub{result: &UsageBillingApplyResult{Applied: true}}
	svc := newGatewayRecordUsageServiceWithBillingRepoForTest(logs, bills, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{})
	svc.userLevelService = newOfferService(group, &offerLevelRepo{}, true)
	for _, tc := range []struct{ upstream, rule string }{{target.Model, target.ID}, {"claude-opus-4", base.ID}} {
		err := svc.RecordUsage(context.Background(), &RecordUsageInput{
			Result:             &ForwardResult{RequestID: tc.rule, Model: target.Model, UpstreamModel: tc.upstream, Usage: ClaudeUsage{InputTokens: 1000, OutputTokens: 100}, Duration: time.Second},
			ChannelUsageFields: ChannelUsageFields{OriginalModel: "client-alias", ChannelMappedModel: target.Model},
			User:               &User{ID: "user"}, APIKey: &APIKey{ID: "key", GroupID: &group.ID, Group: group}, Account: &Account{ID: "account", Platform: PlatformAnthropic},
		})
		require.NoError(t, err)
		require.NotNil(t, bills.lastCmd)
		require.NotNil(t, bills.lastCmd.DynamicRatePlan)
		require.Len(t, bills.lastCmd.DynamicRatePlan.Rules, 1)
		require.Equal(t, tc.rule, bills.lastCmd.DynamicRatePlan.Rules[0].RuleID)
	}
}
