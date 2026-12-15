package ratchet_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/ratchet"
)

func Test_Compare_shouldReportConfig_whenHeadLoosensRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(base, head *config.Rules)
		want   ratchet.Finding
	}{
		{
			name:   "ratchet removed",
			mutate: func(_, head *config.Rules) { head.Ratchet = nil },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet", Detail: "removed"},
		},
		{
			name:   "cognitThreshold raised",
			mutate: func(_, head *config.Rules) { head.Ratchet.CognitThreshold = testCognitThreshold + 6 },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet.cognitThreshold", Base: testCognitThreshold, Head: testCognitThreshold + 6},
		},
		{
			name:   "goLineThreshold raised",
			mutate: func(_, head *config.Rules) { head.Ratchet.GoLineThreshold = testGoLineThreshold + 100 },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet.goLineThreshold", Base: testGoLineThreshold, Head: testGoLineThreshold + 100},
		},
		{
			name:   "tsLineThreshold raised",
			mutate: func(_, head *config.Rules) { head.Ratchet.TSLineThreshold = testTSLineThreshold + 50 },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet.tsLineThreshold", Base: testTSLineThreshold, Head: testTSLineThreshold + 50},
		},
		{
			name:   "coverageFloor lowered",
			mutate: func(_, head *config.Rules) { head.Ratchet.CoverageFloor = testCoverageFloor - 15 },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet.coverageFloor", Base: testCoverageFloor, Head: testCoverageFloor - 15},
		},
		{
			name:   "exclude pattern added",
			mutate: func(_, head *config.Rules) { head.Exclude = []string{"**/*.pb.go", "gen/**"} },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "exclude", Detail: "gen/**"},
		},
		{
			name:   "exclude pattern added twice",
			mutate: func(_, head *config.Rules) { head.Exclude = []string{"**/*.pb.go", "gen/**", "gen/**"} },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "exclude", Detail: "gen/**"},
		},
		{
			name:   "exclude pattern broadened",
			mutate: func(_, head *config.Rules) { head.Exclude = []string{"**/*.go"} },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "exclude", Detail: "**/*.go"},
		},
		{
			name:   "coverageExempt pattern added",
			mutate: func(_, head *config.Rules) { head.Ratchet.CoverageExempt = []string{testExemptDir, "svc/**"} },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet.coverageExempt", Detail: "svc/**"},
		},
		{
			name:   "approver added",
			mutate: func(_, head *config.Rules) { head.Ratchet.Approvers = []string{"alice", "mallory"} },
			want:   ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet.approvers", Detail: "mallory"},
		},
		{
			name: "testWeakening turned off",
			mutate: func(base, _ *config.Rules) {
				base.Ratchet.TestWeakening = true
			},
			want: ratchet.Finding{Metric: ratchet.MetricConfig, Target: "ratchet.testWeakening", Detail: "true -> false"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			in := compareInput(measurement(false), measurement(false))
			tt.mutate(&in.Rules, &in.HeadRules)

			// when
			got := ratchet.Compare(in)

			// then
			assert.Equal(t, []ratchet.Finding{tt.want}, got.Findings)
		})
	}
}

func Test_configFindings_shouldBeRevisited_whenRulesGainField(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		typ  reflect.Type
		want int
	}{
		{"Rules", reflect.TypeFor[config.Rules](), 2},
		{"Ratchet", reflect.TypeFor[config.Ratchet](), 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			// when
			got := tt.typ.NumField()

			// then
			assert.Equal(t, tt.want, got, "a field was added to config.%s: make configFindings judge it, then update this count", tt.name)
		})
	}
}

func Test_Compare_shouldNotReportConfig_whenHeadKeepsOrTightensRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(base, head *config.Rules)
	}{
		{"unchanged", func(_, _ *config.Rules) {}},
		{"cognitThreshold lowered", func(_, head *config.Rules) { head.Ratchet.CognitThreshold = testCognitThreshold - 1 }},
		{"goLineThreshold lowered", func(_, head *config.Rules) { head.Ratchet.GoLineThreshold = testGoLineThreshold - 1 }},
		{"tsLineThreshold lowered", func(_, head *config.Rules) { head.Ratchet.TSLineThreshold = testTSLineThreshold - 1 }},
		{"coverageFloor raised", func(_, head *config.Rules) { head.Ratchet.CoverageFloor = testCoverageFloor + 5 }},
		{"exclude reordered", func(base, head *config.Rules) {
			base.Exclude = []string{"**/*.pb.go", "gen/**"}
			head.Exclude = []string{"gen/**", "**/*.pb.go"}
		}},
		{"exclude pattern removed", func(_, head *config.Rules) { head.Exclude = nil }},
		{"coverageExempt pattern removed", func(_, head *config.Rules) { head.Ratchet.CoverageExempt = nil }},
		{"testWeakening turned on", func(_, head *config.Rules) { head.Ratchet.TestWeakening = true }},
		{"approvers removed", func(_, head *config.Rules) { head.Ratchet.Approvers = nil }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			in := compareInput(measurement(false), measurement(false))
			tt.mutate(&in.Rules, &in.HeadRules)

			// when
			got := ratchet.Compare(in)

			// then
			assert.Empty(t, got.Findings)
		})
	}
}
