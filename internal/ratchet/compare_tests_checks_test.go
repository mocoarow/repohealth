package ratchet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/ratchet"
)

const (
	checkTarget = "p/p.TestA"
	checkFile   = "p/x_test.go"
)

func checkFinding(metric ratchet.Metric, base, head float64, detail string) []ratchet.Finding {
	return []ratchet.Finding{{Metric: metric, Target: checkTarget, Base: base, Head: head, Detail: detail, File: checkFile}}
}

func Test_Compare_shouldSortFindingsByDetail_whenFunctionLosesTwoKinds(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "two-kinds-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{
		{Metric: ratchet.MetricCheckRemoved, Target: checkTarget, Base: 1, Head: 0, Detail: "Equal", File: checkFile},
		{Metric: ratchet.MetricCheckRemoved, Target: checkTarget, Base: 1, Head: 0, Detail: "NoError", File: checkFile},
	}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldNotReport_whenEmptyBecomesLen(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "empty-to-len")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldNotReport_whenMaybeIsRemoved(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "maybe-removed")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldNotReport_whenErrorIsBecomesErrorAsAndNoErrorIsAdded(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "error-is-to-as-plus-no-error")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportWeakenedAndRemovedWithCounts_whenTwoErrorIsBecomeOneErrorContains(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "two-error-is-to-one-contains")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{
		{Metric: ratchet.MetricCheckRemoved, Target: checkTarget, Base: 2, Head: 0, Detail: "ErrorIs ×1", File: checkFile},
		{Metric: ratchet.MetricCheckWeakened, Target: checkTarget, Base: 2, Head: 0, Detail: "ErrorIs -> ErrorContains ×1", File: checkFile},
	}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportCheckRemoved_whenAssertionIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "assertion-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckRemoved, 1, 0, "Equal"), got.Findings)
}

func Test_Compare_shouldReportCheckRemoved_whenTErrorfIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "terrorf-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckRemoved, 1, 0, "t.Fail"), got.Findings)
}

func Test_Compare_shouldReportCheckRemoved_whenAssertExpectationsIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "assert-expectations-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckRemoved, 1, 0, "AssertExpectations"), got.Findings)
}

func Test_Compare_shouldReportCheckWeakened_whenErrorIsBecomesErrorContains(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "error-is-to-contains")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckWeakened, 1, 0, "ErrorIs -> ErrorContains"), got.Findings)
}

func Test_Compare_shouldReportCheckWeakened_whenErrorIsBecomesNoError(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "error-is-to-no-error")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckWeakened, 1, 0, "ErrorIs -> NoError"), got.Findings)
}

func Test_Compare_shouldReportCheckWeakened_whenEqualBecomesNotNil(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "equal-to-not-nil")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckWeakened, 1, 0, "Equal -> NotNil"), got.Findings)
}

func Test_Compare_shouldReportCheckWeakened_whenExpectArgBecomesAnything(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "expect-arg-to-anything")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckWeakened, 1, 0, "EXPECT.value -> EXPECT.any"), got.Findings)
}

func Test_Compare_shouldReportCheckWeakened_whenMaybeIsAdded(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "maybe-added")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckWeakened, 0, 1, "Maybe"), got.Findings)
}

func Test_Compare_shouldReportCheckWeakened_whenNewMockBecomesBareLiteral(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "new-mock-to-bare")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckWeakened, 1, 0, "NewMock -> BareMock"), got.Findings)
}

func Test_Compare_shouldReportCheckRemoved_whenTimesIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "times-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckRemoved, 1, 0, "Times"), got.Findings)
}

func Test_Compare_shouldNotReportWeakened_whenAssertBecomesRequire(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "assert-to-require")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldNotReport_whenNotNilBecomesEqual(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "not-nil-to-equal")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportCheckRemoved_whenEqualBecomesErrorIs(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "equal-to-error-is")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricCheckRemoved, 1, 0, "Equal"), got.Findings)
}
