package coverage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/coverage"
)

func Test_ParseFiles_shouldCountCoveredLinesPerFile_whenReportHasRecords(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("SF:a/x.go\nDA:1,1\nDA:2,0\nend_of_record\nSF:a/y.go\nDA:1,2\nDA:2,5\nend_of_record\n")

	// when
	got, _, err := coverage.ParseFiles(data, "/repo")

	// then
	require.NoError(t, err)
	assert.Equal(t, map[string]coverage.FileLines{
		"a/x.go": {Covered: 1, Lines: 2},
		"a/y.go": {Covered: 2, Lines: 2},
	}, got)
}

func Test_ParseFiles_shouldCountLineOnce_whenFileAppearsInMultipleRecords(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("SF:a/x.go\nDA:1,0\nend_of_record\nSF:a/x.go\nDA:1,1\nend_of_record\n")

	// when
	got, _, err := coverage.ParseFiles(data, "/repo")

	// then
	require.NoError(t, err)
	assert.Equal(t, map[string]coverage.FileLines{"a/x.go": {Covered: 1, Lines: 1}}, got)
}

func Test_ParseFiles_shouldRelativizeAbsolutePath_whenSFIsAbsolute(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("SF:/repo/a/x.go\nDA:1,1\nend_of_record\n")

	// when
	got, _, err := coverage.ParseFiles(data, "/repo")

	// then
	require.NoError(t, err)
	assert.Equal(t, map[string]coverage.FileLines{"a/x.go": {Covered: 1, Lines: 1}}, got)
}

func Test_ParseFiles_shouldSkipRecord_whenSFIsOutsideRepoRoot(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("SF:/other/x.go\nDA:1,1\nend_of_record\n")

	// when
	got, _, err := coverage.ParseFiles(data, "/repo")

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_ParseFiles_shouldCountSkippedRecords_whenSFIsOutsideRoot(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("SF:/other/x.go\nDA:1,1\nend_of_record\nSF:/other/y.go\nDA:1,1\nend_of_record\nSF:a/z.go\nDA:1,1\nend_of_record\n")

	// when
	_, skipped, err := coverage.ParseFiles(data, "/repo")

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, skipped)
}

func Test_ParseFiles_shouldReturnErrMalformedReport_whenDAIsBroken(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("SF:a/x.go\nDA:one,1\nend_of_record\n")

	// when
	_, _, err := coverage.ParseFiles(data, "/repo")

	// then
	require.ErrorIs(t, err, coverage.ErrMalformedReport)
}
