package ratchet

import (
	"slices"
	"strings"

	"github.com/mocoarow/repohealth/internal/source"
	"github.com/mocoarow/repohealth/internal/testinv"
)

const (
	targetPrefix = "Test_"
	nameSep      = "_"
	dirSep       = "/"
)

type declIndex struct {
	inDir    map[string]bool
	anywhere map[string]bool
}

func indexDecls(decls []testinv.Decl) declIndex {
	idx := declIndex{inDir: map[string]bool{}, anywhere: map[string]bool{}}

	for _, d := range decls {
		idx.inDir[d.Dir+dirSep+d.Name] = true
		idx.anywhere[d.Name] = true
	}

	return idx
}

func targetOf(f testinv.Func, decls declIndex) (string, bool) {
	rest, ok := strings.CutPrefix(f.Name, targetPrefix)
	if !ok {
		return "", false
	}

	parts := strings.Split(rest, nameSep)
	candidates := []string{parts[0]}

	if len(parts) > 1 {
		candidates = []string{source.GoMethodName(parts[0], parts[1]), parts[0]}
	}

	for _, name := range candidates {
		if decls.inDir[f.Dir+dirSep+name] {
			return name, true
		}
	}

	return "", false
}

func judgeByTarget(base, head Measurement, removed, added []testinv.Func) ([]funcPair, []testinv.Func) {
	if !base.HasDecls || !head.HasDecls {
		return []funcPair{}, removed
	}

	baseDecls, headDecls := indexDecls(base.Decls), indexDecls(head.Decls)
	renamed, rest := pairRenamed(removed, added, baseDecls, headDecls)
	left := []testinv.Func{}

	for _, f := range rest {
		if !targetGone(f, baseDecls, headDecls) {
			left = append(left, f)
		}
	}

	return renamed, left
}

func targetGone(f testinv.Func, base, head declIndex) bool {
	name, ok := targetOf(f, base)

	return ok && !head.anywhere[name]
}

func pairRenamed(removed, added []testinv.Func, base, head declIndex) ([]funcPair, []testinv.Func) {
	removedOf, addedOf := groupByTarget(removed, base), groupByTarget(added, head)
	pairs := []funcPair{}
	rest := []testinv.Func{}

	for _, f := range removed {
		key, ok := targetKey(f, base)
		from, to := removedOf[key], addedOf[key]

		if ok && len(from) == 1 && len(to) == 1 && dropsTrailingParts(f.Name, to[0].Name) {
			pairs = append(pairs, funcPair{base: f, head: to[0]})
		} else {
			rest = append(rest, f)
		}
	}

	return pairs, rest
}

func targetKey(f testinv.Func, decls declIndex) (string, bool) {
	name, ok := targetOf(f, decls)

	return f.Dir + dirSep + name, ok
}

func groupByTarget(tests []testinv.Func, decls declIndex) map[string][]testinv.Func {
	groups := map[string][]testinv.Func{}

	for _, f := range tests {
		if key, ok := targetKey(f, decls); ok {
			groups[key] = append(groups[key], f)
		}
	}

	return groups
}

func dropsTrailingParts(base, head string) bool {
	baseParts, headParts := strings.Split(base, nameSep), strings.Split(head, nameSep)

	return len(headParts) < len(baseParts) && slices.Equal(headParts, baseParts[:len(headParts)])
}
