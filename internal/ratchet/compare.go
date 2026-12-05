package ratchet

import (
	"cmp"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/source"
)

// Metric identifies what a Finding is about.
type Metric int

const (
	_ Metric = iota
	// MetricConfig means the exclude or ratchet settings changed.
	MetricConfig
	// MetricCoverageBaseline means coverage is needed but the base has none.
	MetricCoverageBaseline
	// MetricCoverage means a package has more uncovered lines and a lower coverage ratio.
	MetricCoverage
	// MetricCoverageFloor means a new package is below the coverage floor.
	MetricCoverageFloor
	// MetricCoverageLost means a package that had coverage no longer has any.
	MetricCoverageLost
	// MetricCognit means the cognitive complexity above the threshold grew.
	MetricCognit
	// MetricLines means the file lines above the threshold grew.
	MetricLines
	// MetricExcluded means the lines left out by the exclude patterns grew.
	MetricExcluded
	// MetricTestRemoved means a test function of the base has no counterpart in the head.
	MetricTestRemoved
	// MetricCaseRemoved means a test lost table rows or literal subtest names.
	MetricCaseRemoved
	// MetricCheckRemoved means a function lost assertions of a kind without a replacement in the same family.
	MetricCheckRemoved
	// MetricCheckWeakened means a function replaced assertions with weaker ones, or added Maybe to a mock expectation.
	MetricCheckWeakened
	// MetricTestDisabled means a function gained skips, a test gained or changed its build constraint,
	// or a test stopped being a test.
	MetricTestDisabled
	// MetricExpectedChanged means an expected value disappeared while the pull request changed non-test Go files
	// that the go command reads.
	MetricExpectedChanged
)

const (
	percentScale = 100.0
	targetSep    = ", "
	buildFile    = "BUILD.bazel"
)

// Finding is one way the head is worse than the base.
type Finding struct {
	Metric Metric
	// Target names the directories involved, or the key of the function for a test finding;
	// empty when the finding is about neither.
	Target     string
	Base, Head float64
	// Detail says what changed within the target; empty when the numbers say enough.
	Detail string
	// File is the test file a test finding points at; empty for other findings.
	File string
}

func newFinding(metric Metric, target string, base, head float64) Finding {
	return Finding{Metric: metric, Target: target, Base: base, Head: head, Detail: "", File: ""}
}

// CompareInput is what Compare needs.
type CompareInput struct {
	Base, Head Measurement
	Changes    []gitlog.Change
	// Rules are the base settings; they decide the thresholds and the approvers.
	Rules config.Rules
	// HeadRules are compared with Rules only to detect a settings change.
	HeadRules config.Rules
	Approval  Approval
}

// Result is the verdict of Compare.
type Result struct {
	// Skipped is true when the base has no ratchet settings.
	Skipped bool
	// Allowed is true when an approved re-run accepts the findings.
	Allowed  bool
	Findings []Finding
}

type dirSet map[string]struct{}

// Compare judges whether the head is worse than the base.
func Compare(in CompareInput) Result {
	rules := in.Rules.Ratchet
	if rules == nil {
		return Result{Skipped: true, Allowed: false, Findings: nil}
	}

	dirs := changedDirs(in.Changes)
	findings := slices.Concat(
		configFindings(in.Rules, in.HeadRules),
		cognitFindings(in.Base, in.Head, dirs, rules.CognitThreshold),
		lineFindings(in.Base, in.Head, dirs, *rules),
		excludedFindings(in.Base, in.Head),
		coverageFindings(in, dirs),
		weakeningFindings(in, *rules),
	)

	if findings == nil {
		findings = []Finding{}
	}

	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(
			cmp.Compare(a.Metric, b.Metric),
			cmp.Compare(a.Target, b.Target),
			cmp.Compare(a.Detail, b.Detail),
			cmp.Compare(a.File, b.File),
		)
	})

	return Result{
		Skipped:  false,
		Allowed:  len(findings) > 0 && in.Approval.Valid(rules.Approvers),
		Findings: findings,
	}
}

func changedDirs(changes []gitlog.Change) dirSet {
	dirs := dirSet{}

	for _, c := range changes {
		for _, p := range []string{c.Path, c.OldPath} {
			if isTracked(p) {
				dirs[path.Dir(p)] = struct{}{}
			}
		}
	}

	return dirs
}

func isTracked(p string) bool {
	if p == "" {
		return false
	}

	return path.Ext(p) == source.GoExt || source.IsScript(p) || path.Base(p) == buildFile
}

func configFindings(base, head config.Rules) []Finding {
	if reflect.DeepEqual(base, head) {
		return nil
	}

	return []Finding{newFinding(MetricConfig, "", 0, 0)}
}

func excludedFindings(base, head Measurement) []Finding {
	if head.ExcludedLines <= base.ExcludedLines {
		return nil
	}

	return []Finding{newFinding(MetricExcluded, "", float64(base.ExcludedLines), float64(head.ExcludedLines))}
}

func cognitFindings(base, head Measurement, dirs dirSet, threshold int) []Finding {
	return risen(MetricCognit, cognitExcess(base, dirs, threshold), cognitExcess(head, dirs, threshold))
}

func cognitExcess(m Measurement, dirs dirSet, threshold int) map[string]int {
	excess := map[string]int{}

	for _, p := range m.Packages {
		if _, ok := dirs[p.Dir]; !ok {
			continue
		}

		for _, c := range p.Cognits {
			excess[p.Dir] += max(0, c-threshold)
		}
	}

	return excess
}

func lineFindings(base, head Measurement, dirs dirSet, rules config.Ratchet) []Finding {
	return risen(MetricLines, lineExcess(base, dirs, rules), lineExcess(head, dirs, rules))
}

func lineExcess(m Measurement, dirs dirSet, rules config.Ratchet) map[string]int {
	excess := map[string]int{}

	for _, f := range m.Files {
		dir := path.Dir(f.Path)
		if _, ok := dirs[dir]; !ok {
			continue
		}

		threshold := rules.TSLineThreshold
		if f.Lang == source.Go {
			threshold = rules.GoLineThreshold
		}

		excess[dir] += max(0, f.Lines-threshold)
	}

	return excess
}

// risen reports a finding when the head total exceeds the base total; summing keeps moves and splits neutral.
func risen(metric Metric, base, head map[string]int) []Finding {
	baseTotal, headTotal := sum(base), sum(head)
	if headTotal <= baseTotal {
		return nil
	}

	targets := []string{}

	for dir, v := range head {
		if v > base[dir] {
			targets = append(targets, dir)
		}
	}

	slices.Sort(targets)

	return []Finding{newFinding(metric, strings.Join(targets, targetSep), float64(baseTotal), float64(headTotal))}
}

func sum(m map[string]int) int {
	total := 0

	for _, v := range m {
		total += v
	}

	return total
}
