package cli

import (
	"fmt"
	"io"
)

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
