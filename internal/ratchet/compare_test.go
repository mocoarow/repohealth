package ratchet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/ratchet"
	"github.com/mocoarow/repohealth/internal/source"
)

const (
	testCognitThreshold = 14
	testGoLineThreshold = 500
	testTSLineThreshold = 400
	testCoverageFloor   = 80.0
	testExemptDir       = "svc/cmd"
)

func testRules() config.Rules {
	return config.Rules{
		Exclude: []string{"**/*.pb.go"},
		Ratchet: &config.Ratchet{
			CognitThreshold: testCognitThreshold,
			GoLineThreshold: testGoLineThreshold,
			TSLineThreshold: testTSLineThreshold,
			CoverageFloor:   testCoverageFloor,
			CoverageExempt:  []string{testExemptDir},
			Approvers:       []string{"alice"},
		},
	}
}

func cognitPkg(dir string, cognits ...int) ratchet.Package {
	return ratchet.Package{Dir: dir, Cognits: cognits}
}

func coveredPkg(dir string, covered, lines int) ratchet.Package {
	return ratchet.Package{Dir: dir, Cognits: []int{1}, Covered: covered, Lines: lines, Measured: lines > 0}
}

func measurement(hasCoverage bool, pkgs ...ratchet.Package) ratchet.Measurement {
	return ratchet.Measurement{HasCoverage: hasCoverage, Packages: pkgs}
}

// measuredBase is a base whose coverage measures a package unrelated to the changed ones.
func measuredBase() ratchet.Measurement {
	return measurement(true, coveredPkg("other", 8, 10))
}

func withFiles(m ratchet.Measurement, files ...ratchet.File) ratchet.Measurement {
	m.Files = files

	return m
}

func modified(p string) gitlog.Change {
	return gitlog.Change{Status: gitlog.Modified, Path: p}
}

func compareInput(base, head ratchet.Measurement, changes ...gitlog.Change) ratchet.CompareInput {
	return ratchet.CompareInput{
		Base:      base,
		Head:      head,
		Changes:   changes,
		Rules:     testRules(),
		HeadRules: testRules(),
	}
}

func Test_Compare_shouldSkip_whenBaseHasNoRatchet(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false, cognitPkg("a", 15)), measurement(false, cognitPkg("a", 16)), modified("a/x.go"))
	in.Rules = config.Rules{}

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, ratchet.Result{Skipped: true}, got)
}

func Test_Compare_shouldReportConfig_whenHeadExcludeDiffers(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(false))
	in.HeadRules.Exclude = []string{"**/*.pb.go", "gen/**"}

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricConfig}}, got.Findings)
}

func Test_Compare_shouldReportConfig_whenHeadRemovesRatchet(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(false))
	in.HeadRules.Ratchet = nil

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricConfig}}, got.Findings)
}

func Test_Compare_shouldReportConfig_whenHeadThresholdDiffers(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(false))
	loosened := *in.HeadRules.Ratchet
	loosened.CognitThreshold = testCognitThreshold + 1
	in.HeadRules.Ratchet = &loosened

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricConfig}}, got.Findings)
}

func Test_Compare_shouldNotReportConfig_whenHeadRulesEqualByContent(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(false))
	copied := *in.HeadRules.Ratchet
	copied.Approvers = []string{"alice"}
	in.HeadRules.Ratchet = &copied
	in.HeadRules.Exclude = []string{"**/*.pb.go"}

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReturnEmptySlice_whenNoFinding(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(false))

	// when
	got := ratchet.Compare(in)

	// then
	assert.NotNil(t, got.Findings)
}

func Test_Compare_shouldReportCognit_whenFunctionRisesAboveThreshold(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false, cognitPkg("a", 15)), measurement(false, cognitPkg("a", 16)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCognit, Target: "a", Base: 1, Head: 2}}, got.Findings)
}

func Test_Compare_shouldListRisenDirs_whenSeveralDirsRise(t *testing.T) {
	t.Parallel()

	// given
	base := measurement(false, cognitPkg("a", 15), cognitPkg("b", 15), cognitPkg("c", 20))
	head := measurement(false, cognitPkg("a", 16), cognitPkg("b", 15), cognitPkg("c", 22))
	in := compareInput(base, head, modified("c/x.go"), modified("b/x.go"), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	require.Len(t, got.Findings, 1)
	assert.Equal(t, "a, c", got.Findings[0].Target)
}

func Test_Compare_shouldPass_whenFunctionIsSplitBelowThreshold(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false, cognitPkg("a", 19)), measurement(false, cognitPkg("a", 12, 15)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldPass_whenFunctionMovesBetweenChangedPackages(t *testing.T) {
	t.Parallel()

	// given
	base := measurement(false, cognitPkg("a", 20), cognitPkg("b"))
	head := measurement(false, cognitPkg("a"), cognitPkg("b", 20))
	in := compareInput(base, head, modified("a/x.go"), modified("b/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldCountDeletedDirOnBaseSide_whenPackageIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	base := measurement(false, cognitPkg("a", 20), cognitPkg("b"))
	head := measurement(false, cognitPkg("b", 20))
	in := compareInput(base, head, gitlog.Change{Status: gitlog.Deleted, Path: "a/x.go"}, modified("b/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldCountOldPath_whenFileIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	base := measurement(false, cognitPkg("old", 20))
	head := measurement(false, cognitPkg("new", 20))
	in := compareInput(base, head, gitlog.Change{Status: gitlog.Renamed, Path: "new/x.go", OldPath: "old/x.go"})

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldIgnoreCognit_whenDirectoryIsNotChanged(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false, cognitPkg("a", 15)), measurement(false, cognitPkg("a", 30)), modified("a/README.md"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldTreatBuildFileAsChange_whenOnlyBazelFileChanges(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false, cognitPkg("a", 15)), measurement(false, cognitPkg("a", 16)), modified("a/BUILD.bazel"))

	// when
	got := ratchet.Compare(in)

	// then
	require.Len(t, got.Findings, 1)
	assert.Equal(t, ratchet.MetricCognit, got.Findings[0].Metric)
}

func Test_Compare_shouldNameRootDirDot_whenFileIsAtRoot(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false, cognitPkg(".", 15)), measurement(false, cognitPkg(".", 16)), modified("main.go"))

	// when
	got := ratchet.Compare(in)

	// then
	require.Len(t, got.Findings, 1)
	assert.Equal(t, ".", got.Findings[0].Target)
}

func goFile(p string, lines int) ratchet.File {
	return ratchet.File{Path: p, Lang: source.Go, Lines: lines}
}

func scriptFile(p string, lines int) ratchet.File {
	return ratchet.File{Path: p, Lang: source.Script, Lines: lines}
}

func Test_Compare_shouldReportLines_whenOversizedFileGrows(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(false), goFile("a/x.go", 600))
	head := withFiles(measurement(false), goFile("a/x.go", 601))
	in := compareInput(base, head, modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricLines, Target: "a", Base: 100, Head: 101}}, got.Findings)
}

func Test_Compare_shouldReportLines_whenOversizedScriptGrows(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(false), scriptFile("web/app.ts", testTSLineThreshold))
	head := withFiles(measurement(false), scriptFile("web/app.ts", testTSLineThreshold+1))
	in := compareInput(base, head, modified("web/app.ts"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricLines, Target: "web", Base: 0, Head: 1}}, got.Findings)
}

func Test_Compare_shouldPass_whenFileGrowsBelowThreshold(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(false), goFile("a/x.go", 400))
	head := withFiles(measurement(false), goFile("a/x.go", 499))
	in := compareInput(base, head, modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldPass_whenOversizedFileMovesToChangedDir(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(false), goFile("a/x.go", 600))
	head := withFiles(measurement(false), goFile("b/x.go", 600))
	in := compareInput(base, head, gitlog.Change{Status: gitlog.Renamed, Path: "b/x.go", OldPath: "a/x.go"})

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldIgnoreLines_whenDirectoryIsNotChanged(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(false), goFile("a/x.go", 600))
	head := withFiles(measurement(false), goFile("a/x.go", 700))
	in := compareInput(base, head, modified("b/y.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportExcluded_whenExcludedLinesGrow(t *testing.T) {
	t.Parallel()

	// given
	base := ratchet.Measurement{ExcludedLines: 10}
	head := ratchet.Measurement{ExcludedLines: 11}

	// when
	got := ratchet.Compare(compareInput(base, head))

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricExcluded, Base: 10, Head: 11}}, got.Findings)
}

func Test_Compare_shouldPass_whenExcludedLinesShrink(t *testing.T) {
	t.Parallel()

	// given
	base := ratchet.Measurement{ExcludedLines: 10}
	head := ratchet.Measurement{ExcludedLines: 9}

	// when
	got := ratchet.Compare(compareInput(base, head))

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportCoverageBaseline_whenBaseHasNoCoverage(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(true, coveredPkg("a", 8, 10)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageBaseline}}, got.Findings)
}

func Test_Compare_shouldSkipCoverage_whenHeadHasNoCoverage(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(true, coveredPkg("a", 8, 10)), measurement(false, coveredPkg("a", 1, 10)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldSkipCoverage_whenOnlyExemptPackageChangedWithoutBaseCoverage(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(true, coveredPkg(testExemptDir, 0, 0)), modified(testExemptDir+"/main.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldSkipCoverage_whenNoGoPackageChanged(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(true, coveredPkg("a", 8, 10)), modified("web/app.tsx"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportCoverage_whenUncoveredRisesAndRatioFalls(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(true, coveredPkg("a", 8, 10)), measurement(true, coveredPkg("a", 8, 20)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverage, Target: "a", Base: 80, Head: 40}}, got.Findings)
}

func Test_Compare_shouldPass_whenCoveredCodeIsAdded(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(true, coveredPkg("a", 5, 10)), measurement(true, coveredPkg("a", 20, 30)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldPass_whenRatioFallsButUncoveredShrinks(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(true, coveredPkg("a", 50, 100)), measurement(true, coveredPkg("a", 1, 3)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportCoverageLost_whenMeasuredPackageBecomesUnmeasured(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(true, coveredPkg("a", 8, 10)), measurement(true, coveredPkg("a", 0, 0)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageLost, Target: "a", Base: 80, Head: 0}}, got.Findings)
}

func Test_Compare_shouldNotReport_whenUnmeasuredPackageStaysUnmeasured(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(
		measurement(true, coveredPkg("a", 0, 0), coveredPkg("b", 8, 10)),
		measurement(true, coveredPkg("a", 0, 0), coveredPkg("b", 8, 10)),
		modified("a/x.go"),
	)

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportCoverageFloor_whenNewPackageIsBelowFloor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		pkg  ratchet.Package
		want float64
	}{
		{name: "measured", pkg: coveredPkg("n", 50, 100), want: 50},
		{name: "unmeasured", pkg: coveredPkg("n", 0, 0), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			in := compareInput(measuredBase(), measurement(true, tt.pkg), modified("n/x.go"))

			// when
			got := ratchet.Compare(in)

			// then
			assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageFloor, Target: "n", Base: 0, Head: tt.want}}, got.Findings)
		})
	}
}

func Test_Compare_shouldPass_whenNewPackageReachesFloor(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measuredBase(), measurement(true, coveredPkg("n", 80, 100)), modified("n/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldSkipCoverage_whenPackageHasNoFunctions(t *testing.T) {
	t.Parallel()

	// given
	noFuncs := ratchet.Package{Dir: "n", Cognits: []int{}}
	in := compareInput(measurement(true), measurement(true, noFuncs), modified("n/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldSkipCoverage_whenPackageIsExempt(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(true), measurement(true, coveredPkg(testExemptDir, 0, 0)), modified(testExemptDir+"/main.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldNotJudgeCoverage_whenPackageIsDeleted(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(true, coveredPkg("a", 8, 10)), measurement(true), gitlog.Change{Status: gitlog.Deleted, Path: "a/x.go"})

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func renameOf(oldPath, newPath string) gitlog.Change {
	return gitlog.Change{Status: gitlog.Renamed, Path: newPath, OldPath: oldPath}
}

func Test_Compare_shouldCompareWithOldPackage_whenWholePackageMoves(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(true, coveredPkg("old", 8, 10)), goFile("old/x.go", 5), goFile("old/y.go", 5))
	head := measurement(true, coveredPkg("new", 2, 10))
	in := compareInput(base, head, renameOf("old/x.go", "new/x.go"), renameOf("old/y.go", "new/y.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverage, Target: "new", Base: 80, Head: 20}}, got.Findings)
}

func Test_Compare_shouldTreatAsNew_whenOnlyPartOfPackageMoves(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(true, coveredPkg("old", 8, 10)), goFile("old/x.go", 5), goFile("old/y.go", 5))
	head := measurement(true, coveredPkg("new", 2, 10))
	in := compareInput(base, head, renameOf("old/x.go", "new/x.go"), gitlog.Change{Status: gitlog.Deleted, Path: "old/y.go"})

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageFloor, Target: "new", Base: 0, Head: 20}}, got.Findings)
}

func Test_Compare_shouldReportCoverageFloor_whenFunctionlessPackageGainsFunctions(t *testing.T) {
	t.Parallel()

	// given
	base := measuredBase()
	base.Packages = append(base.Packages, ratchet.Package{Dir: "a", Cognits: []int{}})
	in := compareInput(base, measurement(true, coveredPkg("a", 2, 10)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageFloor, Target: "a", Base: 0, Head: 20}}, got.Findings)
}

func Test_Compare_shouldTreatAsNew_whenTwoPackagesMoveIntoOneDir(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(true, coveredPkg("a", 8, 10), coveredPkg("b", 8, 10)), goFile("a/x.go", 5), goFile("b/y.go", 5))
	head := measurement(true, coveredPkg("c", 2, 10))
	in := compareInput(base, head, renameOf("a/x.go", "c/x.go"), renameOf("b/y.go", "c/y.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageFloor, Target: "c", Base: 0, Head: 20}}, got.Findings)
}

func Test_Compare_shouldTreatAsNew_whenOldPackageRemainsInHead(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(true, coveredPkg("old", 8, 10)), goFile("old/x.go", 5))
	head := measurement(true, coveredPkg("new", 2, 10), coveredPkg("old", 8, 10))
	in := compareInput(base, head, renameOf("old/x.go", "new/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageFloor, Target: "new", Base: 0, Head: 20}}, got.Findings)
}

func Test_Compare_shouldSortFindings_whenSeveralMetricsFire(t *testing.T) {
	t.Parallel()

	// given
	base := ratchet.Measurement{HasCoverage: false, ExcludedLines: 1, Packages: []ratchet.Package{cognitPkg("a", 15)}}
	head := ratchet.Measurement{HasCoverage: false, ExcludedLines: 2, Packages: []ratchet.Package{cognitPkg("a", 16)}}
	in := compareInput(base, head, modified("a/x.go"))
	in.HeadRules.Exclude = nil

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Metric{ratchet.MetricConfig, ratchet.MetricCognit, ratchet.MetricExcluded}, metrics(got.Findings))
}

func metrics(findings []ratchet.Finding) []ratchet.Metric {
	result := make([]ratchet.Metric, 0, len(findings))

	for _, f := range findings {
		result = append(result, f.Metric)
	}

	return result
}

func Test_Compare_shouldAllow_whenApprovalIsValidAndFindingExists(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(ratchet.Measurement{ExcludedLines: 1}, ratchet.Measurement{ExcludedLines: 2})
	in.Approval = ratchet.Approval{Actor: "alice", Attempt: 2, Labels: []string{ratchet.AllowLabel}}

	// when
	got := ratchet.Compare(in)

	// then
	assert.True(t, got.Allowed)
}

func Test_Compare_shouldNotAllow_whenNoFinding(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false), measurement(false))
	in.Approval = ratchet.Approval{Actor: "alice", Attempt: 2, Labels: []string{ratchet.AllowLabel}}

	// when
	got := ratchet.Compare(in)

	// then
	assert.False(t, got.Allowed)
}

func Test_Compare_shouldNotAllow_whenApprovalIsInvalid(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(ratchet.Measurement{ExcludedLines: 1}, ratchet.Measurement{ExcludedLines: 2})
	in.Approval = ratchet.Approval{Actor: "alice", Attempt: 1, Labels: []string{ratchet.AllowLabel}}

	// when
	got := ratchet.Compare(in)

	// then
	assert.False(t, got.Allowed)
}

func Test_Compare_shouldUseBaseApprovers_whenHeadRulesAddApprover(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(ratchet.Measurement{ExcludedLines: 1}, ratchet.Measurement{ExcludedLines: 2})
	widened := *in.HeadRules.Ratchet
	widened.Approvers = []string{"alice", "mallory"}
	in.HeadRules.Ratchet = &widened
	in.Approval = ratchet.Approval{Actor: "mallory", Attempt: 2, Labels: []string{ratchet.AllowLabel}}

	// when
	got := ratchet.Compare(in)

	// then
	assert.False(t, got.Allowed)
}

func Test_Compare_shouldReportCoverageBaseline_whenBaseCoverageMeasuresNothing(t *testing.T) {
	t.Parallel()

	// given
	unmeasured := ratchet.Package{Dir: "a", Cognits: []int{1}}
	in := compareInput(measurement(true, unmeasured), measurement(true, coveredPkg("a", 1, 10)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricCoverageBaseline}}, got.Findings)
}

func Test_Compare_shouldSkipCoverage_whenNeitherSideHasCoverage(t *testing.T) {
	t.Parallel()

	// given
	in := compareInput(measurement(false, coveredPkg("a", 8, 10)), measurement(false, coveredPkg("a", 1, 10)), modified("a/x.go"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Empty(t, got.Findings)
}

func Test_Compare_shouldReportLines_whenOversizedJSXFileGrows(t *testing.T) {
	t.Parallel()

	// given
	base := withFiles(measurement(false), scriptFile("web/app.jsx", testTSLineThreshold+1))
	head := withFiles(measurement(false), scriptFile("web/app.jsx", testTSLineThreshold+2))
	in := compareInput(base, head, modified("web/app.jsx"))

	// when
	got := ratchet.Compare(in)

	// then
	assert.Equal(t, []ratchet.Finding{{Metric: ratchet.MetricLines, Target: "web", Base: 1, Head: 2}}, got.Findings)
}

func Test_isTracked_shouldReturnWhetherFileCountsAsChange_whenPathIsGiven(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path string
		want bool
	}{
		{path: "a/x_test.go", want: true},
		{path: "a/x.mjs", want: true},
		{path: "a/x.d.ts", want: false},
		{path: "a/BUILD.bazel", want: true},
		{path: "a/README.md", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()

			// given
			// when
			got := ratchet.IsTracked(tt.path)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}
