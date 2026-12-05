package ratchet_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/ratchet"
)

func Test_Compare_shouldNotReport_whenDuplicateKeysAreUnchanged(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "dup-unchanged")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportTestRemoved_whenOneOfDuplicateKeysIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "dup-one-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestX", Base: 1, Head: 0, File: "p/x_windows_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldSortFindingsByFile_whenOnlyFileDiffers(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "dup-both-deleted")
	slices.Reverse(in.Base.TestFuncs)

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{
		{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestX", Base: 1, Head: 0, File: "p/x_linux_test.go"},
		{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestX", Base: 1, Head: 0, File: "p/x_windows_test.go"},
	}
	assert.Equal(t, want, got.Findings)
}
