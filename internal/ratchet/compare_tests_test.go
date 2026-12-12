package ratchet_test

import (
	"io/fs"
	"os"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/ratchet"
	"github.com/mocoarow/repohealth/internal/testinv"
)

const weakeningDir = "testdata/weakening"

func weakeningRules() config.Rules {
	rules := testRules()
	rules.Ratchet.TestWeakening = true

	return rules
}

func inventoryConfig() config.Config {
	return config.Config{Root: "/repo", Version: 1, Areas: []config.Area{{Name: "all", Paths: []string{"."}}}}
}

func inventoryOf(t *testing.T, dir string) ratchet.Measurement {
	t.Helper()

	fsys := os.DirFS(dir)
	files := []string{}

	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			files = append(files, p)
		}

		return nil
	})
	require.NoError(t, err)

	funcs, err := testinv.Go(fsys, inventoryConfig(), files)
	require.NoError(t, err)

	decls, err := testinv.Decls(fsys, files)
	require.NoError(t, err)

	return ratchet.Measurement{TestFuncs: funcs, HasDecls: true, Decls: decls}
}

func weakeningInput(t *testing.T, caseName string, changes ...gitlog.Change) ratchet.CompareInput {
	t.Helper()

	dir := path.Join(weakeningDir, caseName)
	in := compareInput(inventoryOf(t, path.Join(dir, "base")), inventoryOf(t, path.Join(dir, "head")), changes...)
	in.Rules = weakeningRules()
	in.HeadRules = weakeningRules()

	return in
}

func Test_Compare_shouldReportTestRemoved_whenTestFuncIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "func-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestGone", Base: 1, Head: 0, File: "p/x_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportTestRemoved_whenTestFileIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "file-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestGone", Base: 1, Head: 0, File: "p/y_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldNotReportTestRemoved_whenTestIsRenamedUnchanged(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "renamed-unchanged")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldNotReportTestRemoved_whenTestMovesToAnotherPackageUnchanged(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "moved-package")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportTestRemoved_whenTestIsRenamedAndAssertionChanges(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "renamed-assertion-changes")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestOld", Base: 1, Head: 0, File: "p/x_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportTestRemoved_whenFingerprintMatchesSeveralHeadFuncs(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "fingerprint-several")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestA", Base: 1, Head: 0, File: "p/x_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportTestRemoved_whenTestsAreMergedIntoTable(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "merged-into-table")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{
		{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestOne", Base: 1, Head: 0, File: "p/x_test.go"},
		{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestTwo", Base: 1, Head: 0, File: "p/x_test.go"},
	}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldReportTestRemoved_whenTestIsRenamedToNonTest(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "renamed-to-non-test")

	// when
	got := ratchet.Compare(in)

	// then
	want := []ratchet.Finding{{Metric: ratchet.MetricTestRemoved, Target: "p/p.TestA", Base: 1, Head: 0, File: "p/x_test.go"}}
	assert.Equal(t, want, got.Findings)
}

func Test_Compare_shouldNotReportTestRemoved_whenHelperIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "helper-deleted")

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportOnlyConfig_whenOnlyHeadEnablesTestWeakening(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "func-deleted")
	in.Rules = testRules()

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricConfig}}, got.Findings)
}

func Test_Compare_shouldNotJudgeTests_whenTestWeakeningIsDisabled(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "func-deleted")
	in.Rules = testRules()
	in.HeadRules = testRules()

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldNotReport_whenOnlyNewCasesAndChecksAreAdded(t *testing.T) {
	t.Parallel()

	// given
	in := weakeningInput(t, "only-additions", modified("p/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}
