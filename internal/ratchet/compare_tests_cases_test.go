package ratchet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/ratchet"
)

func Test_Compare_shouldReportTestDisabled_whenTestFileGetsGOOSSuffix(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "goos-suffix")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestDisabled, Target: "p/p.TestA", Detail: "build constraint added: windows", File: "p/x_windows_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldNotReportTestDisabled_whenHelperFileGetsBuildConstraint(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "helper-build")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportTestDisabled_whenHelperGainsSkip(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "helper-skip")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestDisabled, Target: "p/p.check", Base: 0, Head: 1, Detail: "t.Skip", File: "p/x_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportCaseRemoved_whenTableRowIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "table-row-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricCaseRemoved, Target: "p/p.TestDouble", Base: 2, Head: 1, Detail: "table rows", File: "p/x_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportCaseRemoved_whenLiteralRunNameDisappears(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "run-name-removed")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricCaseRemoved, Target: "p/p.TestRuns", Base: 1, Head: 0, Detail: `t.Run "b"`, File: "p/x_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportTestDisabled_whenSkipIsAdded(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "skip-added")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricTestDisabled, 0, 1, "t.Skip"), got.Findings)
}

func Test_Compare_shouldReportTestDisabled_whenBuildConstraintChanges(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "build-changes")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricTestDisabled, 0, 0, "build constraint added: manual"), got.Findings)
}

func Test_Compare_shouldReportTestDisabled_whenBuildConstraintIsReplaced(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "build-replaced")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricTestDisabled, 0, 0, "build constraint changed: unit -> manual"), got.Findings)
}

func Test_Compare_shouldNotReportTestDisabled_whenBuildConstraintIsRemoved(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "build-removed")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportTestDisabled_whenTestMovesToFileWithBuildConstraint(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "build-file-move")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestDisabled, Target: "p/p.TestMoved", Detail: "build constraint added: manual", File: "p/y_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportTestDisabled_whenTestSignatureStopsBeingTest(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "signature-not-test")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricTestDisabled, 1, 0, "not a test"), got.Findings)
}
