package cli

import (
	"fmt"
	"io"

	"github.com/mocoarow/repohealth/internal/config"
)

// writeApproversWarning warns about approvers, which loads for older files but no longer has any effect.
func writeApproversWarning(w io.Writer, file string, r *config.Ratchet) error {
	if r == nil || r.Approvers == nil {
		return nil
	}

	if _, err := fmt.Fprintf(w, "warning: %s: ratchet.approvers is ignored\n", file); err != nil {
		return fmt.Errorf("write warning: %w", err)
	}

	return nil
}

func writeSkippedWarning(w io.Writer, file, scope string, skipped int) error {
	if _, err := fmt.Fprintf(w, "warning: %s: %d source records outside %s skipped\n", file, skipped, scope); err != nil {
		return fmt.Errorf("write warning: %w", err)
	}

	return nil
}

func writeUnparsedWarning(w io.Writer, file string) error {
	const format = "warning: go declarations not listed because %s does not parse; removed-target exceptions are off\n"
	if _, err := fmt.Fprintf(w, format, file); err != nil {
		return fmt.Errorf("write warning: %w", err)
	}

	return nil
}
