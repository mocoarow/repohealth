package ratchet_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/ratchet"
)

func repeatedFindings(n int) ratchet.Result {
	return ratchet.Result{Findings: slices.Repeat([]ratchet.Finding{{Metric: ratchet.MetricLines, Base: 1, Head: 2}}, n)}
}

func Test_WriteAnnotations_shouldEndWithSummaryNotice_whenFindingsExceedShownLimit(t *testing.T) {
	t.Parallel()

	// given
	n := ratchet.MaxShownAnnotations + 1
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, repeatedFindings(n)))

	// then
	lines := strings.Split(strings.TrimSuffix(w.String(), "\n"), "\n")
	want := fmt.Sprintf("::notice title=ratchet::GitHub shows only %d annotations; see the Step Summary for all %d findings.",
		ratchet.MaxShownAnnotations, n)
	assert.Equal(t, want, lines[len(lines)-1])
}

func Test_WriteAnnotations_shouldWriteOneLinePerFinding_whenFindingsExceedShownLimit(t *testing.T) {
	t.Parallel()

	// given
	n := ratchet.MaxShownAnnotations + 1
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, repeatedFindings(n)))

	// then
	assert.Equal(t, n, strings.Count(w.String(), "::error "))
}

func Test_WriteAnnotations_shouldNotAddNotice_whenFindingsReachShownLimit(t *testing.T) {
	t.Parallel()

	// given
	w := &bytes.Buffer{}

	// when
	require.NoError(t, ratchet.WriteAnnotations(w, repeatedFindings(ratchet.MaxShownAnnotations)))

	// then
	assert.NotContains(t, w.String(), "::notice")
}
