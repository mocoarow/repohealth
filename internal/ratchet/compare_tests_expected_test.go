package ratchet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/ratchet"
)

func Test_Compare_shouldReportExpectedChanged_whenProductionFileIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	renamed := gitlog.Change{Status: gitlog.Renamed, Path: "p/x.go.orig", OldPath: "p/x.go"}
	in := weakeningInput(t, "want-changes", renamed)

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricExpectedChanged, 1, 0, "1"), got.Findings)
}

func Test_Compare_shouldNotReportExpectedChanged_whenOnlyTestdataGoChanged(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "want-changes", modified("p/testdata/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportExpectedChanged_whenWantChangesWithProductionChange(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "want-changes", modified("p/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricExpectedChanged, 1, 0, "1"), got.Findings)
}

func Test_Compare_shouldReportExpectedChanged_whenWantBecomesGot(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "want-becomes-got", modified("p/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricExpectedChanged, 1, 0, "want"), got.Findings)
}

func Test_Compare_shouldReportExpectedChanged_whenTableWantFieldChanges(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "table-want-changes", modified("p/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, checkFinding(ratchet.MetricExpectedChanged, 1, 0, "want=2"), got.Findings)
}

func Test_Compare_shouldNotReportExpectedChanged_whenNoProductionGoChanged(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "want-changes", modified("p/x_test.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}
