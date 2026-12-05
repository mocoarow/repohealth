package ratchet

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/mocoarow/repohealth/internal/testinv"
)

const (
	kindArrow = " -> "
	countMark = " ×"
)

type family int

const (
	_ family = iota
	familyError
	familyValue
	familyMockArg
	familyMockCtor
)

// strength places a check kind in its family; a lower tier is stronger.
type strength struct {
	family family
	tier   int
}

func strengths() map[string]strength {
	families := []struct {
		family family
		tiers  [][]string
	}{
		{familyError, [][]string{
			{testinv.KindErrorIs, testinv.KindErrorAs},
			{testinv.KindErrorContains, testinv.KindEqualError},
			{testinv.KindError},
			{testinv.KindNoError},
		}},
		{familyValue, [][]string{
			{
				testinv.KindEqual, testinv.KindEqualValues, testinv.KindExactly,
				testinv.KindJSONEq, testinv.KindYAMLEq, testinv.KindElementsMatch,
			},
			{testinv.KindLen, testinv.KindContains, testinv.KindSubset},
			{
				testinv.KindNotNil, testinv.KindNotEmpty, testinv.KindNotZero, testinv.KindTrue,
				testinv.KindNil, testinv.KindEmpty, testinv.KindZero, testinv.KindFalse,
			},
		}},
		{familyMockArg, [][]string{{testinv.KindExpectValue}, {testinv.KindExpectAny}}},
		{familyMockCtor, [][]string{{testinv.KindNewMock}, {testinv.KindBareMock}}},
	}

	table := map[string]strength{}

	for _, f := range families {
		for i, kinds := range f.tiers {
			for _, kind := range kinds {
				table[kind] = strength{family: f.family, tier: i + 1}
			}
		}
	}

	return table
}

// isWeakMarker reports a kind whose presence weakens a check, so losing it is never a finding.
func isWeakMarker(kind string) bool {
	return kind == testinv.KindMaybe || kind == testinv.KindExpectAny || kind == testinv.KindBareMock
}

func checkKind(c testinv.Check) string {
	return c.Kind
}

func checkFindings(p funcPair, table map[string]strength) []Finding {
	base, head := countValues(p.base.Checks, checkKind), countValues(p.head.Checks, checkKind)
	gained := map[string]int{}

	for kind, n := range head {
		if n > base[kind] {
			gained[kind] = n - base[kind]
		}
	}

	out := []Finding{}

	for _, kind := range lostKinds(base, head, table) {
		lost := absorb(kind, base[kind]-head[kind], gained, table)
		out = append(out, lostFindings(p.head, kind, base[kind], head[kind], lost)...)
	}

	maybe := testinv.KindMaybe
	if head[maybe] > base[maybe] {
		out = append(out, testFinding(MetricCheckWeakened, p.head, base[maybe], head[maybe], maybe))
	}

	return out
}

// lostChecks splits the checks a kind lost into the ones replaced by weaker kinds and the ones removed.
type lostChecks struct {
	weaker   []string
	weakened int
	removed  int
}

// lostFindings reports a lost kind; when it is both weakened and removed, each detail carries its count.
func lostFindings(f testinv.Func, kind string, base, head int, lost lostChecks) []Finding {
	weakenedDetail := kind + kindArrow + strings.Join(lost.weaker, targetSep)
	removedDetail := kind

	if lost.weakened > 0 && lost.removed > 0 {
		weakenedDetail += countMark + strconv.Itoa(lost.weakened)
		removedDetail += countMark + strconv.Itoa(lost.removed)
	}

	out := []Finding{}

	if lost.weakened > 0 {
		out = append(out, testFinding(MetricCheckWeakened, f, base, head, weakenedDetail))
	}

	if lost.removed > 0 {
		out = append(out, testFinding(MetricCheckRemoved, f, base, head, removedDetail))
	}

	return out
}

// lostKinds returns the kinds that decreased, ranked kinds first from the strongest, so that each claims replacements in turn.
func lostKinds(base, head map[string]int, table map[string]strength) []string {
	kinds := slices.DeleteFunc(dropped(base, head), isWeakMarker)

	slices.SortStableFunc(kinds, func(a, b string) int {
		sa, aRanked := table[a]
		sb, bRanked := table[b]

		return cmp.Or(
			compareBool(bRanked, aRanked),
			cmp.Compare(sa.family, sb.family),
			cmp.Compare(sa.tier, sb.tier),
		)
	})

	return kinds
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	default:
		return -1
	}
}

// absorb takes lost checks of kind out of gained: replacements as strong or stronger offset them,
// weaker ones weaken them, and the rest are removed.
func absorb(kind string, lost int, gained map[string]int, table map[string]strength) lostChecks {
	out := lostChecks{weaker: []string{}, weakened: 0, removed: lost}

	own, ok := table[kind]
	if !ok {
		return out
	}

	for _, c := range replacements(own, gained, table) {
		if out.removed == 0 {
			break
		}

		take := min(out.removed, gained[c])
		gained[c] -= take
		out.removed -= take

		if table[c].tier > own.tier {
			out.weaker = append(out.weaker, c)
			out.weakened += take
		}
	}

	slices.Sort(out.weaker)

	return out
}

// replacements lists the gained kinds of own's family: as strong or stronger first, then weaker, nearest first.
func replacements(own strength, gained map[string]int, table map[string]strength) []string {
	out := []string{}

	for kind, n := range gained {
		if s, ok := table[kind]; ok && n > 0 && s.family == own.family {
			out = append(out, kind)
		}
	}

	distance := func(kind string) (bool, int) {
		tier := table[kind].tier

		return tier > own.tier, max(tier-own.tier, own.tier-tier)
	}

	slices.SortFunc(out, func(a, b string) int {
		aWeaker, aDist := distance(a)
		bWeaker, bDist := distance(b)

		return cmp.Or(compareBool(aWeaker, bWeaker), cmp.Compare(aDist, bDist), cmp.Compare(a, b))
	})

	return out
}
