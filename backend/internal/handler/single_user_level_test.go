package handler

import (
	"github.com/AsukaCC/EasySub2api/internal/service"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestSingleUserLevelBillingResponse(t *testing.T) {
	level := .75
	response := buildKeyBillingInfoWithPlan(&service.APIKey{Group: &service.Group{RateMultiplier: .2, PeakRateEnabled: true, PeakRateMultiplier: 3}}, &service.UserRatePlan{
		EffectiveBaseMultiplier: .15, EffectiveMultiplier: .075, UserLevelMultiplier: &level, SelectedDynamicRuleID: "discount",
		DynamicCandidates: []service.DynamicRateCandidate{{RuleID: "discount", DiscountCoefficient: .5, ApplyUserMultiplier: true}},
	}, time.Now())
	require.Equal(t, .75, *response.UserLevelMultiplier)
	require.Equal(t, .75, *response.UserRateMultiplier)
	require.Equal(t, .5, *response.DynamicRateMultiplier)
	require.Equal(t, .15, response.EffectiveBaseMultiplier)
	require.Equal(t, .075, response.EffectiveRateMultiplier)
	require.False(t, response.PeakRateEnabled)
	require.Nil(t, response.PeakRateMultiplier)
}

func TestSingleUserLevelBillingResponseWithoutStacking(t *testing.T) {
	level, group := .75, .2
	response := buildKeyBillingInfoWithPlan(&service.APIKey{Group: &service.Group{RateMultiplier: group}}, &service.UserRatePlan{
		EffectiveBaseMultiplier: .15, EffectiveMultiplier: .16, UserLevelMultiplier: &level,
		GroupRuleMultiplier: &group, SelectedDynamicRuleID: "discount",
		DynamicCandidates: []service.DynamicRateCandidate{{RuleID: "discount", DiscountCoefficient: .8}},
	}, time.Now())
	require.Equal(t, level, *response.UserLevelMultiplier)
	require.Equal(t, 1.0, *response.UserRateMultiplier)
	require.Equal(t, .8, *response.DynamicRateMultiplier)
	require.Equal(t, group, response.ResolvedRateMultiplier)
	require.Equal(t, group, response.EffectiveBaseMultiplier)
	require.Equal(t, .16, response.EffectiveRateMultiplier)
}
