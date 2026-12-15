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
	settingApprovers     = "ratchet.approvers"
	settingTestWeakening = "ratchet.testWeakening"
	ratchetRemovedDetail = "removed"
	weakeningOffDetail   = "true -> false"
)

// configFindings reports the settings the head loosened; base must have a ratchet section.
func configFindings(base, head config.Rules) []Finding {
	findings := addedEntries(config.ExcludeKey, base.Exclude, head.Exclude)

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

	findings = append(findings, addedEntries(config.CoverageExemptKey, base.CoverageExempt, head.CoverageExempt)...)
	findings = append(findings, addedEntries(settingApprovers, base.Approvers, head.Approvers)...)

	if base.TestWeakening && !head.TestWeakening {
		findings = append(findings, detailFinding(settingTestWeakening, weakeningOffDetail))
	}

	return findings
}

// addedEntries reports each entry of head that base lacks; a rewritten entry counts as added.
func addedEntries(setting string, base, head []string) []Finding {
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
