package ratchet

import (
	"slices"
	"strconv"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/source"
	"github.com/mocoarow/repohealth/internal/testinv"
)

const (
	detailRows    = "table rows"
	detailSkip    = "t.Skip"
	detailNotTest = "not a test"
	runDetail     = "t.Run "
	buildAdded    = "build constraint added: "
	buildChanged  = "build constraint changed: "
	removedTest   = 1
	testFlagSep   = ":"
)

type funcPair struct {
	base, head testinv.Func
}

func testFinding(metric Metric, f testinv.Func, base, head int, detail string) Finding {
	return Finding{Metric: metric, Target: f.Key(), Base: float64(base), Head: float64(head), Detail: detail, File: f.File}
}

func weakeningFindings(in CompareInput, rules config.Ratchet) []Finding {
	if !rules.TestWeakening {
		return nil
	}

	pairs, removed, added := pairFuncs(in.Base.TestFuncs, in.Head.TestFuncs)
	renamed, removed := judgeByTarget(in.Base, in.Head, removed, added)
	expected := changesProduction(in.Changes)
	table := strengths()
	findings := []Finding{}

	for _, f := range removed {
		findings = append(findings, testFinding(MetricTestRemoved, f, removedTest, 0, ""))
	}

	for _, p := range slices.Concat(pairs, renamed) {
		findings = slices.Concat(findings, caseFindings(p), disabledFindings(p), checkFindings(p, table))

		if expected {
			findings = append(findings, expectedFindings(p)...)
		}
	}

	return findings
}

// fingerprintKey keeps tests and other functions apart, so a test renamed into a helper is not paired.
func fingerprintKey(f testinv.Func) string {
	if f.Fingerprint == "" {
		return ""
	}

	return strconv.FormatBool(f.Test) + testFlagSep + f.Fingerprint
}

func fileKey(f testinv.Func) string {
	return f.Key() + testFlagSep + f.File
}

// pairFuncs pairs the functions by key and file, then by key, then the rest by fingerprint;
// it returns the base tests and the head tests left unpaired.
func pairFuncs(base, head []testinv.Func) ([]funcPair, []testinv.Func, []testinv.Func) {
	byFile, baseRest, headRest := pairBy(base, head, fileKey)
	byKey, baseRest, headRest := pairBy(baseRest, headRest, testinv.Func.Key)
	byPrint, baseLeft, headLeft := pairBy(baseRest, headRest, fingerprintKey)

	return slices.Concat(byFile, byKey, byPrint), onlyTests(baseLeft), onlyTests(headLeft)
}

func onlyTests(funcs []testinv.Func) []testinv.Func {
	tests := []testinv.Func{}

	for _, f := range funcs {
		if f.Test {
			tests = append(tests, f)
		}
	}

	return tests
}

// pairBy pairs the functions whose key appears exactly once on each side.
func pairBy(base, head []testinv.Func, key func(testinv.Func) string) ([]funcPair, []testinv.Func, []testinv.Func) {
	baseCount, headCount := countValues(base, key), countValues(head, key)
	unique := func(f testinv.Func) bool {
		k := key(f)

		return k != "" && baseCount[k] == 1 && headCount[k] == 1
	}

	headOf := map[string]testinv.Func{}
	headRest := []testinv.Func{}

	for _, f := range head {
		if unique(f) {
			headOf[key(f)] = f
		} else {
			headRest = append(headRest, f)
		}
	}

	pairs := []funcPair{}
	baseRest := []testinv.Func{}

	for _, f := range base {
		if unique(f) {
			pairs = append(pairs, funcPair{base: f, head: headOf[key(f)]})
		} else {
			baseRest = append(baseRest, f)
		}
	}

	return pairs, baseRest, headRest
}

func countValues[T any](items []T, value func(T) string) map[string]int {
	counts := map[string]int{}

	for _, item := range items {
		counts[value(item)]++
	}

	return counts
}

func identity(s string) string {
	return s
}

// dropped returns, sorted, the values that head has fewer of than base.
func dropped(base, head map[string]int) []string {
	out := []string{}

	for v, n := range base {
		if head[v] < n {
			out = append(out, v)
		}
	}

	slices.Sort(out)

	return out
}

func changesProduction(changes []gitlog.Change) bool {
	return slices.ContainsFunc(changes, func(c gitlog.Change) bool {
		return source.IsGoProduction(c.Path) || source.IsGoProduction(c.OldPath)
	})
}

func caseFindings(p funcPair) []Finding {
	out := []Finding{}

	if p.head.Cases < p.base.Cases {
		out = append(out, testFinding(MetricCaseRemoved, p.head, p.base.Cases, p.head.Cases, detailRows))
	}

	base, head := countValues(p.base.Runs, identity), countValues(p.head.Runs, identity)
	for _, name := range dropped(base, head) {
		out = append(out, testFinding(MetricCaseRemoved, p.head, base[name], head[name], runDetail+strconv.Quote(name)))
	}

	return out
}

func disabledFindings(p funcPair) []Finding {
	out := []Finding{}

	if p.head.Skips > p.base.Skips {
		out = append(out, testFinding(MetricTestDisabled, p.head, p.base.Skips, p.head.Skips, detailSkip))
	}

	if detail, ok := buildChange(p.base.Build, p.head.Build); ok && p.base.Test {
		out = append(out, testFinding(MetricTestDisabled, p.head, 0, 0, detail))
	}

	if p.base.Test && !p.head.Test {
		out = append(out, testFinding(MetricTestDisabled, p.head, removedTest, 0, detailNotTest))
	}

	return out
}

// buildChange reports a constraint the head adds or replaces; dropping one runs the test more often.
func buildChange(base, head string) (string, bool) {
	switch {
	case head == "" || head == base:
		return "", false
	case base == "":
		return buildAdded + head, true
	default:
		return buildChanged + base + kindArrow + head, true
	}
}

func expectedValues(f testinv.Func) []string {
	out := slices.Clone(f.Expected)

	for _, c := range f.Checks {
		if c.Expected != "" {
			out = append(out, c.Expected)
		}
	}

	return out
}

func expectedFindings(p funcPair) []Finding {
	base := countValues(expectedValues(p.base), identity)
	head := countValues(expectedValues(p.head), identity)
	exprs := dropped(base, head)
	out := make([]Finding, 0, len(exprs))

	for _, expr := range exprs {
		out = append(out, testFinding(MetricExpectedChanged, p.head, base[expr], head[expr], expr))
	}

	return out
}
