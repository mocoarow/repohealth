package ratchet_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/ratchet"
)

const (
	summaryPRHead  = "1111111111111111111111111111111111111111"
	summaryBaseRev = "2222222222222222222222222222222222222222"
)

func Test_Metric_String_shouldReturnName_whenMetricIsKnown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		metric ratchet.Metric
		want   string
	}{
		{ratchet.MetricConfig, "config"},
		{ratchet.MetricCoverageBaseline, "coverage-baseline"},
		{ratchet.MetricCoverage, "coverage"},
		{ratchet.MetricCoverageFloor, "coverage-floor"},
		{ratchet.MetricCoverageLost, "coverage-lost"},
		{ratchet.MetricCognit, "cognit"},
		{ratchet.MetricLines, "lines"},
		{ratchet.MetricExcluded, "excluded"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			// given
			// when
			got := tt.metric.String()

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_Metric_String_shouldReturnFallback_whenMetricIsUnknown(t *testing.T) {
	t.Parallel()

	// given
	m := ratchet.Metric(99)

	// when
	got := m.String()

	// then
	assert.Equal(t, "metric(99)", got)
}

func Test_WriteSummary_shouldListFindings_whenResultHasFindings(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{
		{Metric: ratchet.MetricCognit, Target: "a, b", Base: 3, Head: 7.5},
	}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	want := "## Health ratchet\n\n" +
		"Head `" + summaryPRHead + "`, base `" + summaryBaseRev + "`.\n\n" +
		"| Metric | Target | Base | Head | Allowed |\n" +
		"| --- | --- | ---: | ---: | --- |\n" +
		"| cognit | a, b | 3 | 7.5 | no |\n"
	assert.Equal(t, want, w.String())
}

func Test_WriteSummary_shouldMarkAllowed_whenResultIsAllowed(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Allowed: true, Findings: []ratchet.Finding{{Metric: ratchet.MetricExcluded, Base: 1, Head: 5}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| excluded |  | 1 | 5 | yes |\n")
}

func Test_WriteSummary_shouldEscapeTableCell_whenTargetHasSpecialCharacter(t *testing.T) {
	t.Parallel()

	tests := []struct{ name, target, want string }{
		{"pipe", "a|b", "| lines | a\\|b |"},
		{"newline", "a\nb", "| lines | a b |"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricLines, Target: tt.target}}}
			w := &bytes.Buffer{}

			// when
			require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

			// then
			assert.Contains(t, w.String(), tt.want)
		})
	}
}

func Test_WriteAnnotations_shouldRoundNumbers_whenValueHasManyDecimals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		head float64
		want string
	}{
		{"repeating", 250.0 / 3.0, "::error title=ratchet::coverage: 0 -> 83.33\n"},
		{"integer", 80, "::error title=ratchet::coverage: 0 -> 80\n"},
		{"one decimal", 7.5, "::error title=ratchet::coverage: 0 -> 7.5\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricCoverage, Head: tt.head}}}
			w := &bytes.Buffer{}

			// when
			require.NoError(t, ratchet.WriteAnnotations(w, r))

			// then
			assert.Equal(t, tt.want, w.String())
		})
	}
}

func Test_WriteSummary_shouldSayNotJudged_whenResultIsSkipped(t *testing.T) {
	t.Parallel()

	// given
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, ratchet.Result{Skipped: true}))

	// then
	assert.Contains(t, w.String(), "Not judged: the base rules have no ratchet section.\n")
}

func Test_WriteSummary_shouldSayNoFindings_whenResultHasNone(t *testing.T) {
	t.Parallel()

	// given
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, ratchet.Result{Findings: []ratchet.Finding{}}))

	// then
	assert.Contains(t, w.String(), "No findings.\n")
}

func Test_WriteAnnotations_shouldWriteErrorLine_whenResultIsNotAllowed(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricCognit, Target: "a, b", Base: 3, Head: 7.5}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::error title=ratchet::cognit a, b: 3 -> 7.5\n", w.String())
}

func Test_WriteAnnotations_shouldEscapeCommandCharacters_whenTargetHasThem(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricLines, Target: "a%b\r\n::error::x"}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::error title=ratchet::lines a%25b%0D%0A::error::x: 0 -> 0\n", w.String())
}
