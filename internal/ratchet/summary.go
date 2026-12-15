package ratchet

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	skippedText      = "Not judged: the base rules have no ratchet section."
	noFindingsText   = "No findings."
	annotationError  = "error"
	annotationWarn   = "warning"
	annotationNotice = "notice"
	annotationTitle  = "ratchet"
	displayDecimals  = 2
	yes              = "yes"
	no               = "no"
	// maxExpectedDetail is how many characters of an expected-changed expression the reports show.
	maxExpectedDetail = 80
	ellipsis          = "…"
	// maxShownAnnotations is how many error or warning annotations GitHub shows for one step.
	maxShownAnnotations = 10
	overflowText        = "GitHub shows only %d annotations; see the Step Summary for all %d findings."
)

// String returns the name of the metric used in annotations and the summary.
func (m Metric) String() string {
	if name, ok := metricNames()[m]; ok {
		return name
	}

	return fmt.Sprintf("metric(%d)", int(m))
}

func metricNames() map[Metric]string {
	return map[Metric]string{
		MetricConfig:           "config",
		MetricCoverageBaseline: "coverage-baseline",
		MetricCoverage:         "coverage",
		MetricCoverageFloor:    "coverage-floor",
		MetricCoverageLost:     "coverage-lost",
		MetricCognit:           "cognit",
		MetricLines:            "lines",
		MetricExcluded:         "excluded",
		MetricTestRemoved:      "test-removed",
		MetricCaseRemoved:      "case-removed",
		MetricCheckRemoved:     "check-removed",
		MetricCheckWeakened:    "check-weakened",
		MetricTestDisabled:     "test-disabled",
		MetricExpectedChanged:  "expected-changed",
	}
}

// escapeCommand protects the message of a GitHub workflow command from breaking out of its line.
func escapeCommand(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

// escapeProperty protects a property value of a GitHub workflow command.
func escapeProperty(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C").Replace(s)
}

func escapeCell(s string) string {
	return strings.NewReplacer("|", `\|`, "\r", " ", "\n", " ").Replace(s)
}

// codeCell shows s verbatim in a table cell: the fence is one backtick longer than any run inside s.
func codeCell(s string) string {
	if s == "" {
		return ""
	}

	longest, run := 0, 0

	for _, r := range s {
		if r != '`' {
			run = 0

			continue
		}

		run++
		longest = max(longest, run)
	}

	fence := strings.Repeat("`", longest+1)

	return fence + " " + escapeCell(s) + " " + fence
}

func formatNumber(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(strconv.FormatFloat(v, 'f', displayDecimals, 64), "0"), ".")
}

// WriteAnnotations writes one GitHub workflow command per finding: errors, or warnings when the result is allowed.
func WriteAnnotations(w io.Writer, r Result) error {
	if r.Skipped {
		return writeAnnotation(w, annotationNotice, skippedText)
	}

	level := annotationError
	if r.Allowed {
		level = annotationWarn
	}

	for _, f := range r.Findings {
		if err := writeFileAnnotation(w, level, f.File, annotationMessage(f)); err != nil {
			return err
		}
	}

	if len(r.Findings) > maxShownAnnotations {
		return writeAnnotation(w, annotationNotice, fmt.Sprintf(overflowText, maxShownAnnotations, len(r.Findings)))
	}

	return nil
}

func annotationMessage(f Finding) string {
	subject := f.Metric.String()
	if f.Target != "" {
		subject += " " + f.Target
	}

	detail := displayDetail(f)
	if detailOnly(f) {
		return subject + ": " + detail
	}

	msg := fmt.Sprintf("%s: %s -> %s", subject, formatNumber(f.Base), formatNumber(f.Head))
	if detail != "" {
		msg += " (" + detail + ")"
	}

	return msg
}

// detailOnly reports a finding whose numbers carry no meaning, so the reports show only its detail.
func detailOnly(f Finding) bool {
	return f.Detail != "" && f.Base == 0 && f.Head == 0
}

func displayDetail(f Finding) string {
	if f.Metric != MetricExpectedChanged {
		return f.Detail
	}

	runes := []rune(f.Detail)
	if len(runes) <= maxExpectedDetail {
		return f.Detail
	}

	return string(runes[:maxExpectedDetail]) + ellipsis
}

func writeAnnotation(w io.Writer, level, msg string) error {
	return writeFileAnnotation(w, level, "", msg)
}

func writeFileAnnotation(w io.Writer, level, file, msg string) error {
	props := "title=" + annotationTitle
	if file != "" {
		props = "file=" + escapeProperty(file) + "," + props
	}

	if _, err := fmt.Fprintf(w, "::%s %s::%s\n", level, props, escapeCommand(msg)); err != nil {
		return fmt.Errorf("write annotation: %w", err)
	}

	return nil
}

// WriteSummary writes the verdict as Markdown, naming the pull request head and the base it was compared with.
func WriteSummary(w io.Writer, prHead, baseRev string, r Result) error {
	var b strings.Builder

	fmt.Fprintf(&b, "## Health ratchet\n\nHead `%s`, base `%s`.\n\n", prHead, baseRev)

	switch {
	case r.Skipped:
		b.WriteString(skippedText + "\n")
	case len(r.Findings) == 0:
		b.WriteString(noFindingsText + "\n")
	default:
		writeFindingTable(&b, r)
	}

	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}

	return nil
}

func writeFindingTable(b *strings.Builder, r Result) {
	allowed := no
	if r.Allowed {
		allowed = yes
	}

	b.WriteString("| Metric | Target | Detail | Base | Head | Allowed |\n| --- | --- | --- | ---: | ---: | --- |\n")

	for _, f := range r.Findings {
		base, head := formatNumber(f.Base), formatNumber(f.Head)
		if detailOnly(f) {
			base, head = "", ""
		}

		fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s |\n",
			f.Metric, escapeCell(f.Target), codeCell(displayDetail(f)), base, head, allowed)
	}
}
