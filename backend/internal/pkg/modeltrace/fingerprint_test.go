package modeltrace

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
)

// Golden probabilities were generated with the pinned upstream JavaScript scorer
// with public reference outputs and a synthetic library-external sample.
func TestUpstreamParity(t *testing.T) {
	body, err := os.ReadFile("testdata/parity.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name     string
		Outputs  []string
		Expected Result
	}
	if err := json.Unmarshal(body, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			var samples [][]int
			for _, output := range tc.Outputs {
				samples = append(samples, ParseNumbers(output))
			}
			result, err := Analyze(t.Context(), samples)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.Expected
			if result.Decision != want.Decision || result.AcceptedModel != want.AcceptedModel || result.RejectReason != want.RejectReason {
				t.Errorf("got %q model=%q reason=%q, want %q model=%q reason=%q",
					result.Decision, result.AcceptedModel, result.RejectReason, want.Decision, want.AcceptedModel, want.RejectReason)
			}
			if len(result.Models) != len(want.Models) || len(result.Families) != len(want.Families) {
				t.Fatal("candidate count mismatch")
			}
			if result.UnknownProbability == nil || want.UnknownProbability == nil || math.Abs(*result.UnknownProbability-*want.UnknownProbability) > 1e-10 {
				t.Fatal("unknown probability differs from upstream")
			}
			total := *result.UnknownProbability
			for i, got := range result.Models {
				candidate := want.Models[i]
				if got.Model != candidate.Model || got.Family != candidate.Family || math.Abs(got.Probability-candidate.Probability) > 1e-10 {
					t.Errorf("got %+v, want %+v", got, candidate)
				}
				total += got.Probability
			}
			if math.Abs(total-1) > 1e-12 {
				t.Fatal("probabilities do not sum to one")
			}
			familyTotal := *result.UnknownProbability
			for i, family := range result.Families {
				expected := want.Families[i]
				if family.Family != expected.Family || family.Name != expected.Name || math.Abs(family.Probability-expected.Probability) > 1e-10 {
					t.Errorf("got %+v, want %+v", family, expected)
				}
				familyTotal += family.Probability
			}
			if math.Abs(familyTotal-1) > 1e-12 {
				t.Fatal("family probabilities do not sum to one")
			}
		})
	}
}

func TestParserAndValidation(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []int
	}{
		{"requested 300 numbers: 12, 42, 355, 0, 356", []int{12, 42, 355}},
		{"1,2,3 abc 4 5", []int{1, 2, 3}},
		{"12 个数字：4，5，6", []int{4, 5, 6}},
		{"No numeric output", nil},
	} {
		if got := ParseNumbers(tc.text); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: got %v want %v", tc.text, got, tc.want)
		}
	}
	if _, err := Analyze(context.Background(), [][]int{{1}, {2}, {3}}); err == nil {
		t.Fatal("accepted insufficient numbers")
	}
	if _, err := Analyze(context.Background(), nil); err == nil {
		t.Fatal("accepted incomplete samples")
	}
	if MinimumNumbers(300) != 165 {
		t.Fatal("minimum diverged from upstream")
	}
	seen := map[int]bool{}
	for _, challenge := range Challenges() {
		if seen[challenge.Expected] || challenge.Expected < 308 || challenge.Expected > 342 {
			t.Fatal("invalid challenge length")
		}
		seen[challenge.Expected] = true
	}
	if len(seen) != 3 {
		t.Fatal("three distinct challenges required")
	}
}
