package ratchet

import (
	"slices"

	"github.com/mocoarow/repohealth/internal/config"
)

const (
	settingRatchet       = "ratchet"
	settingCognit        = "ratchet.cognitThreshold"
	settingGoLines       = "ratchet.goLineThreshold"
	settingTSLines       = "ratchet.tsLineThreshold"
	settingCoverageFloor = "ratchet.coverageFloor"
	settingTestWeakening = "ratchet.testWeakening"
	ratchetRemovedDetail = "removed"
	weakeningOffDetail   = "true -> false"
)

// configFindings reports the settings the head loosened; base must have a ratchet section.
func configFindings(base, head config.Rules) []Finding {
	findings := addedPatterns(config.ExcludeKey, base.Exclude, head.Exclude)

	if head.Ratchet == nil {
		return append(findings, detailFinding(settingRatchet, ratchetRemovedDetail))
	}

	return append(findings, ratchetFindings(*base.Ratchet, *head.Ratchet)...)
}

func ratchetFindings(base, head config.Ratchet) []Finding {
	thresholds := []struct {
		setting    string
		base, head int
	}{
		{settingCognit, base.CognitThreshold, head.CognitThreshold},
		{settingGoLines, base.GoLineThreshold, head.GoLineThreshold},
		{settingTSLines, base.TSLineThreshold, head.TSLineThreshold},
	}

	var findings []Finding

	for _, t := range thresholds {
		if t.head > t.base {
			findings = append(findings, newFinding(MetricConfig, t.setting, float64(t.base), float64(t.head)))
		}
	}

	if head.CoverageFloor < base.CoverageFloor {
		findings = append(findings, newFinding(MetricConfig, settingCoverageFloor, base.CoverageFloor, head.CoverageFloor))
	}

	findings = append(findings, addedPatterns(config.CoverageExemptKey, base.CoverageExempt, head.CoverageExempt)...)

	if base.TestWeakening && !head.TestWeakening {
		findings = append(findings, detailFinding(settingTestWeakening, weakeningOffDetail))
	}

	return findings
}

// addedPatterns reports each pattern of head that base lacks; a rewritten pattern counts as added.
func addedPatterns(setting string, base, head []string) []Finding {
	var findings []Finding

	seen := map[string]struct{}{}

	for _, p := range head {
		if _, ok := seen[p]; ok || slices.Contains(base, p) {
			continue
		}

		seen[p] = struct{}{}
		findings = append(findings, detailFinding(setting, p))
	}

	return findings
}

func detailFinding(setting, detail string) Finding {
	return Finding{Metric: MetricConfig, Target: setting, Base: 0, Head: 0, Detail: detail, File: ""}
}
