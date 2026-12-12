package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/ratchet"
)

const outputPerm = 0o600

func runMeasure(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("measure", flag.ContinueOnError)
	root := fs.String("root", ".", "git work tree to measure")
	rulesPath := fs.String("rules", config.FileName, "path to the configuration file holding the rules")
	coveragePath := fs.String("coverage", "", "path to an lcov report")
	out := fs.String("out", "", "file to write the measurement JSON to (required)")

	if done, err := parseFlags(fs, args, stdout, stderr); done {
		return err
	}

	if *out == "" {
		return writeFlags(stderr, fs, fmt.Errorf("%w: measure: -out is required", ErrUsage))
	}

	rules, err := loadRules(*rulesPath, stderr)
	if err != nil {
		return fmt.Errorf("measure: %w", err)
	}

	m, err := measureTo(ctx, *root, rules, *coveragePath, *out)
	if err != nil {
		return fmt.Errorf("measure: %w", err)
	}

	if _, err := fmt.Fprintf(stdout, "wrote measurement to %s\n", *out); err != nil {
		return fmt.Errorf("write result: %w", err)
	}

	if m.UnparsedFile != "" {
		if err := writeUnparsedWarning(stderr, m.UnparsedFile); err != nil {
			return err
		}
	}

	if m.CoverageSkipped > 0 {
		return writeSkippedWarning(stderr, *coveragePath, "the root", m.CoverageSkipped)
	}

	return nil
}

// measureTo writes the measurement to out and returns it.
func measureTo(ctx context.Context, root string, rules config.Rules, coveragePath, out string) (ratchet.Measurement, error) {
	var (
		lcov []byte
		err  error
	)

	if coveragePath != "" {
		lcov, err = readFile(coveragePath)
		if err != nil {
			return ratchet.Measurement{}, fmt.Errorf("read coverage: %w", err)
		}
	}

	m, err := ratchet.Measure(ctx, ratchet.MeasureInput{Root: root, Rules: rules, Coverage: lcov})
	if err != nil {
		return ratchet.Measurement{}, fmt.Errorf("%s: %w", root, err)
	}

	data, err := json.Marshal(m)
	if err != nil {
		return ratchet.Measurement{}, fmt.Errorf("encode: %w", err)
	}

	if err := writeFile(out, append(data, '\n')); err != nil {
		return ratchet.Measurement{}, fmt.Errorf("write %s: %w", out, err)
	}

	return m, nil
}

func readFile(name string) ([]byte, error) {
	return inDir(name, func(dir *os.Root, base string) ([]byte, error) { return dir.ReadFile(base) })
}

func writeFile(name string, data []byte) error {
	_, err := inDir(name, func(dir *os.Root, base string) ([]byte, error) {
		return nil, dir.WriteFile(base, data, outputPerm)
	})

	return err
}

func inDir(name string, fn func(dir *os.Root, base string) ([]byte, error)) ([]byte, error) {
	dir, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return nil, fmt.Errorf("open directory: %w", err)
	}

	defer func() {
		if err := dir.Close(); err != nil {
			slog.Error("close directory", "name", name, "error", err)
		}
	}()

	return fn(dir, filepath.Base(name))
}
