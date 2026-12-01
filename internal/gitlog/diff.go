package gitlog

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// ChangeStatus is how a file differs between two revisions.
type ChangeStatus int

const (
	_ ChangeStatus = iota
	// Added means the file exists only in the later revision.
	Added
	// Modified means the file exists in both revisions with different content or type.
	Modified
	// Deleted means the file exists only in the earlier revision.
	Deleted
	// Renamed means git detected the file moved from OldPath to Path.
	Renamed
)

// Change is one file that differs between two revisions.
type Change struct {
	Status ChangeStatus
	Path   string
	// OldPath is the path in the earlier revision; set only when Status is Renamed.
	OldPath string
}

// ErrInvalidRevision reports a revision that is not a full object name.
var ErrInvalidRevision = errors.New("revision is not a full object name")

// fullObjectName matches SHA-1 and SHA-256 names; diff-tree --stdin silently ignores anything else.
var fullObjectName = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// ValidateRevision returns ErrInvalidRevision unless rev is a full object name.
func ValidateRevision(rev string) error {
	if !fullObjectName.MatchString(rev) {
		return fmt.Errorf("%w: %q", ErrInvalidRevision, rev)
	}

	return nil
}

// Diff lists the files that differ between base and head in dir. Both must be full object names.
func Diff(ctx context.Context, dir, base, head string) ([]Change, error) {
	for _, rev := range []string{base, head} {
		if err := ValidateRevision(rev); err != nil {
			return nil, err
		}
	}

	out, err := run(dir, strings.NewReader(head+" "+base+"\n"), exec.CommandContext(ctx, "git",
		"diff-tree", "--stdin", "--always", "-r", "-M", "--name-status", "-z", "--relative"))
	if err != nil {
		return nil, err
	}

	tokens := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	if tokens[0] != head {
		return nil, fmt.Errorf("%w: diff-tree of %s starts with %q", ErrUnexpectedOutput, head, tokens[0])
	}

	return parseChanges(tokens[1:])
}

func parseChanges(tokens []string) ([]Change, error) {
	changes := []Change{}

	for i := 0; i < len(tokens); {
		status := tokens[i]
		i++

		pathCount := 1
		if strings.HasPrefix(status, "R") {
			pathCount = 2
		}

		if i+pathCount > len(tokens) {
			return nil, fmt.Errorf("%w: status %q without path", ErrUnexpectedOutput, status)
		}

		change, err := newChange(status, tokens[i:i+pathCount])
		if err != nil {
			return nil, err
		}

		changes = append(changes, change)
		i += pathCount
	}

	return changes, nil
}

func newChange(status string, paths []string) (Change, error) {
	switch {
	case status == "A":
		return Change{Status: Added, Path: paths[0], OldPath: ""}, nil
	case status == "M", status == "T":
		return Change{Status: Modified, Path: paths[0], OldPath: ""}, nil
	case status == "D":
		return Change{Status: Deleted, Path: paths[0], OldPath: ""}, nil
	case strings.HasPrefix(status, "R"):
		return Change{Status: Renamed, Path: paths[1], OldPath: paths[0]}, nil
	default:
		return Change{}, fmt.Errorf("%w: status %q", ErrUnexpectedOutput, status)
	}
}
