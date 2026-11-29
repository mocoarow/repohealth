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
