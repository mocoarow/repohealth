package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/cli"
	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/ratchet"
)

func measureOutput(t *testing.T) (string, ratchet.Measurement) {
	t.Helper()

	root := newGoRepo(t, nil)
	out := filepath.Join(t.TempDir(), "measure.json")
	lcov := filepath.Join(t.TempDir(), "lcov.info")
	require.NoError(t, os.WriteFile(lcov, []byte("SF:a/a.go\nDA:3,1\nend_of_record\n"), 0o600))
	args := []string{"measure", "-root", root, "-rules", filepath.Join(root, config.FileName), "-coverage", lcov, "-out", out}

	require.NoError(t, cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, &bytes.Buffer{}))

	dir, err := os.OpenRoot(filepath.Dir(out))
	require.NoError(t, err)

	defer func() { require.NoError(t, dir.Close()) }()

	data, err := dir.ReadFile(filepath.Base(out))
	require.NoError(t, err)

	var got ratchet.Measurement
	require.NoError(t, json.Unmarshal(data, &got))

	return root, got
}

func Test_runMeasure_shouldWriteRev_whenFlagsAreValid(t *testing.T) {
	t.Parallel()

	// given
	// when
	root, got := measureOutput(t)

	// then
	assert.Equal(t, runGit(t, root, "rev-parse", "HEAD"), got.Rev)
}

func Test_runMeasure_shouldWriteHasCoverage_whenCoverageFlagIsGiven(t *testing.T) {
	t.Parallel()

	// given
	// when
	_, got := measureOutput(t)

	// then
	assert.True(t, got.HasCoverage)
}

func Test_runMeasure_shouldWriteNoCoverage_whenCoverageFlagIsOmitted(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, nil)
	out := filepath.Join(t.TempDir(), "measure.json")
	args := []string{"measure", "-root", root, "-rules", filepath.Join(root, config.FileName), "-out", out}

	// when
	require.NoError(t, cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, &bytes.Buffer{}))

	// then
	dir, err := os.OpenRoot(filepath.Dir(out))
	require.NoError(t, err)

	defer func() { require.NoError(t, dir.Close()) }()

	data, err := dir.ReadFile(filepath.Base(out))
	require.NoError(t, err)

	var got ratchet.Measurement
	require.NoError(t, json.Unmarshal(data, &got))
	assert.False(t, got.HasCoverage)
}

func Test_runMeasure_shouldFail_whenCoverageFileIsMissing(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, nil)
	args := []string{
		"measure", "-root", root, "-rules", filepath.Join(root, config.FileName),
		"-coverage", filepath.Join(t.TempDir(), "none.info"), "-out", filepath.Join(t.TempDir(), "o.json"),
	}

	// when
	err := cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, &bytes.Buffer{})

	// then
	require.ErrorIs(t, err, os.ErrNotExist)
}

func Test_runMeasure_shouldWritePackages_whenFlagsAreValid(t *testing.T) {
	t.Parallel()

	// given
	// when
	_, got := measureOutput(t)

	// then
	assert.Equal(t, []ratchet.Package{{Dir: "a", Cognits: []int{0}, Covered: 1, Lines: 1, Measured: true}}, got.Packages)
}

func Test_runMeasure_shouldWarn_whenCoverageHasRecordsOutsideRoot(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, nil)
	lcov := filepath.Join(t.TempDir(), "lcov.info")
	require.NoError(t, os.WriteFile(lcov, []byte("SF:/elsewhere/a.go\nDA:3,1\nend_of_record\n"), 0o600))
	args := []string{
		"measure", "-root", root, "-rules", filepath.Join(root, config.FileName),
		"-coverage", lcov, "-out", filepath.Join(t.TempDir(), "o.json"),
	}
	stderr := &bytes.Buffer{}

	// when
	require.NoError(t, cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, stderr))

	// then
	assert.Equal(t, "warning: "+lcov+": 1 source records outside the root skipped\n", stderr.String())
}

func Test_runMeasure_shouldNotWarn_whenCoverageHasNoRecordsOutsideRoot(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, nil)
	lcov := filepath.Join(t.TempDir(), "lcov.info")
	require.NoError(t, os.WriteFile(lcov, []byte("SF:a/a.go\nDA:3,1\nend_of_record\n"), 0o600))
	args := []string{
		"measure", "-root", root, "-rules", filepath.Join(root, config.FileName),
		"-coverage", lcov, "-out", filepath.Join(t.TempDir(), "o.json"),
	}
	stderr := &bytes.Buffer{}

	// when
	require.NoError(t, cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, stderr))

	// then
	assert.Empty(t, stderr.String())
}

func Test_runMeasure_shouldWarnIgnoredApprovers_whenRulesSetApprovers(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, map[string]string{"rules.yml": approversYAML})
	rules := filepath.Join(root, "rules.yml")
	args := []string{"measure", "-root", root, "-rules", rules, "-out", filepath.Join(t.TempDir(), "o.json")}
	stderr := &bytes.Buffer{}

	// when
	require.NoError(t, cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, stderr))

	// then
	assert.Equal(t, "warning: "+rules+": ratchet.approvers is ignored\n", stderr.String())
}

func Test_runMeasure_shouldWarn_whenExcludedGoFileDoesNotParse(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, map[string]string{
		"b/tmpl.go": "package b\n\nfunc {\n",
		"rules.yml": configYAML + "exclude: [b/tmpl.go]\n",
	})
	args := []string{"measure", "-root", root, "-rules", filepath.Join(root, "rules.yml"), "-out", filepath.Join(t.TempDir(), "o.json")}
	stderr := &bytes.Buffer{}

	// when
	require.NoError(t, cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, stderr))

	// then
	assert.Equal(t, "warning: go declarations not listed because b/tmpl.go does not parse; removed-target exceptions are off\n", stderr.String())
}

func Test_runMeasure_shouldFail_whenOutIsMissing(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, nil)
	args := []string{"measure", "-root", root, "-rules", filepath.Join(root, config.FileName)}

	// when
	err := cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, &bytes.Buffer{})

	// then
	require.ErrorIs(t, err, cli.ErrUsage)
}

func Test_runMeasure_shouldFail_whenRulesFileIsMissing(t *testing.T) {
	t.Parallel()

	// given
	root := newGoRepo(t, nil)
	args := []string{"measure", "-root", root, "-rules", filepath.Join(root, "none.yml"), "-out", filepath.Join(t.TempDir(), "o.json")}

	// when
	err := cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, &bytes.Buffer{})

	// then
	require.ErrorIs(t, err, os.ErrNotExist)
}
