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
)

// String returns the name of the metric used in annotations and the summary.
func (m Metric) String() string {
	switch m {
	case MetricConfig:
		return "config"
	case MetricCoverageBaseline:
		return "coverage-baseline"
	case MetricCoverage:
		return "coverage"
	case MetricCoverageFloor:
		return "coverage-floor"
	case MetricCoverageLost:
		return "coverage-lost"
	case MetricCognit:
		return "cognit"
	case MetricLines:
		return "lines"
	case MetricExcluded:
		return "excluded"
	default:
		return fmt.Sprintf("metric(%d)", int(m))
	}
}

// escapeCommand protects the message of a GitHub workflow command from breaking out of its line.
func escapeCommand(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

func escapeCell(s string) string {
	return strings.NewReplacer("|", `\|`, "\r", " ", "\n", " ").Replace(s)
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
		subject := f.Metric.String()
		if f.Target != "" {
			subject += " " + f.Target
		}

		msg := fmt.Sprintf("%s: %s -> %s", subject, formatNumber(f.Base), formatNumber(f.Head))

		if err := writeAnnotation(w, level, msg); err != nil {
			return err
		}
	}

	return nil
}

func writeAnnotation(w io.Writer, level, msg string) error {
	if _, err := fmt.Fprintf(w, "::%s title=%s::%s\n", level, annotationTitle, escapeCommand(msg)); err != nil {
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

	b.WriteString("| Metric | Target | Base | Head | Allowed |\n| --- | --- | ---: | ---: | --- |\n")

	for _, f := range r.Findings {
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s |\n",
			f.Metric, escapeCell(f.Target), formatNumber(f.Base), formatNumber(f.Head), allowed)
	}
}
