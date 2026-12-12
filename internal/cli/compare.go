package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/ratchet"
)

// ErrWorse reports that the head is worse than the base.
var ErrWorse = errors.New("health got worse")

type compareFlags struct {
	base, head, rules, headRules string
	repo, prHead, summary        string
}

func (c compareFlags) missing() string {
	required := []struct{ name, value string }{
		{"-base", c.base}, {"-head", c.head}, {"-rules", c.rules}, {"-head-rules", c.headRules},
	}

	for _, r := range required {
		if r.value == "" {
			return r.name
		}
	}

	return ""
}

func runCompare(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)

	var c compareFlags

	fs.StringVar(&c.base, "base", "", "measurement JSON of the base (required)")
	fs.StringVar(&c.head, "head", "", "measurement JSON of the head (required)")
	fs.StringVar(&c.rules, "rules", "", "configuration file of the base (required)")
	fs.StringVar(&c.headRules, "head-rules", "", "configuration file of the head (required)")
	fs.StringVar(&c.repo, "repo", ".", "git repository holding both revisions")
	fs.StringVar(&c.prHead, "pr-head", "", "commit of the pull request head shown in the summary; defaults to the head measurement's revision")
	fs.StringVar(&c.summary, "summary", "", "Markdown file to append the summary to")

	if done, err := parseFlags(fs, args, stdout, stderr); done {
		return err
	}

	if name := c.missing(); name != "" {
		return writeFlags(stderr, fs, fmt.Errorf("%w: compare: %s is required", ErrUsage, name))
	}

	if c.prHead != "" {
		if err := gitlog.ValidateRevision(c.prHead); err != nil {
			return writeFlags(stderr, fs, fmt.Errorf("%w: compare: -pr-head: %w", ErrUsage, err))
		}
	}

	result, err := compareTo(ctx, c, stdout, stderr)
	if err != nil {
		return fmt.Errorf("compare: %w", err)
	}

	if len(result.Findings) > 0 {
		return ErrWorse
	}

	return nil
}

func compareTo(ctx context.Context, c compareFlags, stdout, stderr io.Writer) (ratchet.Result, error) {
	in, err := loadCompareInput(ctx, c, stderr)
	if err != nil {
		return ratchet.Result{}, err
	}

	result := ratchet.Compare(in)

	if err := ratchet.WriteAnnotations(stdout, result); err != nil {
		return ratchet.Result{}, fmt.Errorf("write result: %w", err)
	}

	if c.summary != "" {
		prHead := c.prHead
		if prHead == "" {
			prHead = in.Head.Rev
		}

		if err := appendSummary(c.summary, prHead, in.Base.Rev, result); err != nil {
			return ratchet.Result{}, fmt.Errorf("write %s: %w", c.summary, err)
		}
	}

	return result, nil
}

func loadCompareInput(ctx context.Context, c compareFlags, stderr io.Writer) (ratchet.CompareInput, error) {
	var in ratchet.CompareInput

	var err error

	if in.Base, err = readMeasurement(c.base); err != nil {
		return in, err
	}

	if in.Head, err = readMeasurement(c.head); err != nil {
		return in, err
	}

	if in.Rules, err = loadRules(c.rules, stderr); err != nil {
		return in, err
	}

	if in.HeadRules, err = loadRules(c.headRules, stderr); err != nil {
		return in, err
	}

	if in.Rules.Ratchet != nil {
		if in.Changes, err = gitlog.Diff(ctx, c.repo, in.Base.Rev, in.Head.Rev); err != nil {
			return in, fmt.Errorf("diff %s: %w", c.repo, err)
		}
	}

	return in, nil
}

func readMeasurement(name string) (ratchet.Measurement, error) {
	var m ratchet.Measurement

	data, err := readFile(name)
	if err != nil {
		return m, fmt.Errorf("read %s: %w", name, err)
	}

	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("decode %s: %w", name, err)
	}

	return m, nil
}

func appendSummary(name, prHead, baseRev string, r ratchet.Result) error {
	_, err := inDir(name, func(dir *os.Root, base string) (_ []byte, err error) {
		f, err := dir.OpenFile(base, os.O_APPEND|os.O_CREATE|os.O_WRONLY, outputPerm)
		if err != nil {
			return nil, fmt.Errorf("open file: %w", err)
		}

		defer func() {
			if cerr := f.Close(); cerr != nil {
				err = errors.Join(err, fmt.Errorf("close file: %w", cerr))
			}
		}()

		if err := ratchet.WriteSummary(f, prHead, baseRev, r); err != nil {
			return nil, fmt.Errorf("summary: %w", err)
		}

		return nil, nil
	})

	return err
}
