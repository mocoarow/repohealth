package ratchet_test

import (
	"bytes"
	"strings"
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
		{ratchet.MetricTestRemoved, "test-removed"},
		{ratchet.MetricCaseRemoved, "case-removed"},
		{ratchet.MetricCheckRemoved, "check-removed"},
		{ratchet.MetricCheckWeakened, "check-weakened"},
		{ratchet.MetricTestDisabled, "test-disabled"},
		{ratchet.MetricExpectedChanged, "expected-changed"},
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
		"| Metric | Target | Detail | Base | Head | Allowed |\n" +
		"| --- | --- | --- | ---: | ---: | --- |\n" +
		"| cognit | a, b |  | 3 | 7.5 | no |\n"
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
	assert.Contains(t, w.String(), "| excluded |  |  | 1 | 5 | yes |\n")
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

func Test_WriteSummary_shouldShowDetail_whenFindingHasDetail(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{
		{Metric: ratchet.MetricCheckWeakened, Target: "p/p.TestA", Base: 1, Head: 0, Detail: "a|b"},
	}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| check-weakened | p/p.TestA | ` a\\|b ` | 1 | 0 | no |\n")
}

func Test_WriteAnnotations_shouldAppendDetail_whenFindingHasDetail(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{
		{Metric: ratchet.MetricCheckWeakened, Target: "p/p.TestA", Base: 1, Head: 0, Detail: "ErrorIs -> NoError"},
	}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::error title=ratchet::check-weakened p/p.TestA: 1 -> 0 (ErrorIs -> NoError)\n", w.String())
}

func Test_WriteAnnotations_shouldAddFile_whenFindingHasFile(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{
		{Metric: ratchet.MetricCheckRemoved, Target: "p/p.TestA", Base: 1, Head: 0, Detail: "Equal", File: "p/x_test.go"},
	}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::error file=p/x_test.go,title=ratchet::check-removed p/p.TestA: 1 -> 0 (Equal)\n", w.String())
}

func Test_WriteAnnotations_shouldEscapeFile_whenFileHasPropertyCharacters(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestA", Base: 1, File: "a,b:c%"}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::error file=a%2Cb%3Ac%25,title=ratchet::test-removed p/p.TestA: 1 -> 0\n", w.String())
}

func Test_WriteAnnotations_shouldOmitNumbers_whenFindingHasOnlyDetail(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{
		{Metric: ratchet.MetricTestDisabled, Target: "p/p.TestA", Detail: "build constraint added: manual", File: "p/x_test.go"},
	}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::error file=p/x_test.go,title=ratchet::test-disabled p/p.TestA: build constraint added: manual\n", w.String())
}

func Test_WriteSummary_shouldLeaveNumbersEmpty_whenFindingHasOnlyDetail(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{
		{Metric: ratchet.MetricTestDisabled, Target: "p/p.TestA", Detail: "build constraint added: manual", File: "p/x_test.go"},
	}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| test-disabled | p/p.TestA | ` build constraint added: manual ` |  |  | no |\n")
}

func longExpectedFinding() ratchet.Finding {
	return ratchet.Finding{
		Metric: ratchet.MetricExpectedChanged, Target: "p/p.TestA", Base: 1, Head: 0,
		Detail: strings.Repeat("あ", ratchet.MaxExpectedDetail+1),
	}
}

func Test_WriteSummary_shouldTruncateDetail_whenExpectedIsLong(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{longExpectedFinding()}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| ` "+strings.Repeat("あ", ratchet.MaxExpectedDetail)+"… ` |")
}

func Test_WriteAnnotations_shouldTruncateDetail_whenExpectedIsLong(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{longExpectedFinding()}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::error title=ratchet::expected-changed p/p.TestA: 1 -> 0 ("+strings.Repeat("あ", ratchet.MaxExpectedDetail)+"…)\n", w.String())
}

func Test_WriteSummary_shouldKeepDetail_whenExpectedFitsLimit(t *testing.T) {
	t.Parallel()

	// given
	detail := strings.Repeat("あ", ratchet.MaxExpectedDetail)
	r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricExpectedChanged, Target: "p/p.TestA", Base: 1, Detail: detail}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| ` "+detail+" ` | 1 | 0 |")
}

func Test_WriteSummary_shouldKeepDetail_whenNonExpectedDetailIsLong(t *testing.T) {
	t.Parallel()

	// given
	detail := strings.Repeat("あ", ratchet.MaxExpectedDetail+1)
	r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricCaseRemoved, Target: "p/p.TestA", Base: 1, Detail: detail}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| ` "+detail+" ` | 1 | 0 |")
}

func Test_WriteSummary_shouldRenderDetailAsCode_whenDetailHasMarkdown(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricExpectedChanged, Target: "p/p.TestA", Base: 1, Detail: `want="**x**"`}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| ` want=\"**x**\" ` | 1 | 0 |")
}

func Test_WriteSummary_shouldLengthenCodeFence_whenDetailHasBackticks(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Findings: []ratchet.Finding{{Metric: ratchet.MetricExpectedChanged, Target: "p/p.TestA", Base: 1, Detail: "a`b``c"}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteSummary(w, summaryPRHead, summaryBaseRev, r))

	// then
	assert.Contains(t, w.String(), "| ``` a`b``c ``` | 1 | 0 |")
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

func Test_WriteAnnotations_shouldWriteWarningLine_whenResultIsAllowed(t *testing.T) {
	t.Parallel()

	// given
	r := ratchet.Result{Allowed: true, Findings: []ratchet.Finding{{Metric: ratchet.MetricCognit, Target: "a, b", Base: 3, Head: 7.5}}}
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, r))

	// then
	assert.Equal(t, "::warning title=ratchet::cognit a, b: 3 -> 7.5\n", w.String())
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
