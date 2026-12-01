package ratchet

import (
	"path"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/source"
)

func coverageFindings(in CompareInput, dirs dirSet) []Finding {
	if !in.Head.HasCoverage {
		return nil
	}

	judged := judgedPackages(in.Head, dirs, *in.Rules.Ratchet)
	if len(judged) == 0 {
		return nil
	}

	if !baseMeasuresAnything(in.Base) {
		return []Finding{newFinding(MetricCoverageBaseline, "", 0, 0)}
	}

	lookup := newCounterparts(in)
	findings := []Finding{}

	for _, p := range judged {
		if f, ok := judgePackage(p, lookup.find(p.Dir), *in.Rules.Ratchet); ok {
			findings = append(findings, f)
		}
	}

	return findings
}

// baseMeasuresAnything is false for an empty report or one whose paths miss the root, which would leave every package unjudged.
func baseMeasuresAnything(m Measurement) bool {
	if !m.HasCoverage {
		return false
	}

	for _, p := range m.Packages {
		if p.Measured {
			return true
		}
	}

	return false
}

// judgedPackages are the changed packages that have functions and are not exempt from coverage.
func judgedPackages(m Measurement, dirs dirSet, rules config.Ratchet) []Package {
	judged := []Package{}

	for _, p := range m.Packages {
		if _, ok := dirs[p.Dir]; ok && len(p.Cognits) > 0 && !rules.Exempt(p.Dir) {
			judged = append(judged, p)
		}
	}

	return judged
}

// counterparts finds the base package a head package is compared with.
type counterparts struct {
	base     Measurement
	baseDirs map[string]Package
	headDirs map[string]struct{}
	renames  map[string]string
}

func newCounterparts(in CompareInput) counterparts {
	c := counterparts{
		base:     in.Base,
		baseDirs: map[string]Package{},
		headDirs: map[string]struct{}{},
		renames:  map[string]string{},
	}

	for _, p := range in.Base.Packages {
		c.baseDirs[p.Dir] = p
	}

	for _, p := range in.Head.Packages {
		c.headDirs[p.Dir] = struct{}{}
	}

	for _, ch := range in.Changes {
		if ch.Status == gitlog.Renamed {
			c.renames[ch.OldPath] = path.Dir(ch.Path)
		}
	}

	return c
}

// find ignores base packages without functions: they were never judged, so they are no baseline.
func (c counterparts) find(dir string) *Package {
	if p, ok := c.baseDirs[dir]; ok {
		if len(p.Cognits) == 0 {
			return nil
		}

		return &p
	}

	return c.movedFrom(dir)
}

// movedFrom returns the only package that moved whole into dir; several candidates would make the result depend on order.
func (c counterparts) movedFrom(dir string) *Package {
	var found *Package

	for _, old := range c.base.Packages {
		if _, inHead := c.headDirs[old.Dir]; inHead || len(old.Cognits) == 0 || !c.movedWhole(old.Dir, dir) {
			continue
		}

		if found != nil {
			return nil
		}

		found = &old
	}

	return found
}

// movedWhole is true only when every Go file of oldDir was renamed into newDir.
func (c counterparts) movedWhole(oldDir, newDir string) bool {
	found := false

	for _, f := range c.base.Files {
		if f.Lang != source.Go || path.Dir(f.Path) != oldDir {
			continue
		}

		if to, ok := c.renames[f.Path]; !ok || to != newDir {
			return false
		}

		found = true
	}

	return found
}

func judgePackage(p Package, counterpart *Package, rules config.Ratchet) (Finding, bool) {
	head := ratio(p)

	if counterpart == nil {
		return newFinding(MetricCoverageFloor, p.Dir, 0, head), head < rules.CoverageFloor
	}

	if !counterpart.Measured {
		return newFinding(0, "", 0, 0), false
	}

	base := ratio(*counterpart)

	if !p.Measured {
		return newFinding(MetricCoverageLost, p.Dir, base, head), true
	}

	worse := p.Lines-p.Covered > counterpart.Lines-counterpart.Covered && head < base

	return newFinding(MetricCoverage, p.Dir, base, head), worse
}

func ratio(p Package) float64 {
	if p.Lines == 0 {
		return 0
	}

	return float64(p.Covered) / float64(p.Lines) * percentScale
}
