package gitlog_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/gitlog"
)

const diffBaseCommit = `commit refs/heads/main
mark :1
committer t <t@example.com> DATE
data 0
M 100644 inline old/mod.txt
data 11
before-body
M 100644 inline old/del.txt
data 11
delete-body
M 100644 inline old/move.txt
data 26
a long enough body to move
`

const diffHeadCommitPrefix = `commit refs/heads/main
mark :2
committer t <t@example.com> DATE
data 0
from :1
`

func diffRevs(t *testing.T, dir string) (string, string) {
	t.Helper()

	return strings.TrimSpace(mustGit(t, dir, "rev-parse", "main~1")), strings.TrimSpace(mustGit(t, dir, "rev-parse", "main"))
}

func Test_Diff_shouldReturnRenamed_whenFileIsMoved(t *testing.T) {
	t.Parallel()

	// given
	dir := newRepo(t, diffBaseCommit+diffHeadCommitPrefix+"D old/move.txt\nM 100644 inline new/move.txt\ndata 26\na long enough body to move\n")
	base, head := diffRevs(t, dir)

	// when
	changes, err := gitlog.Diff(t.Context(), dir, base, head)

	// then
	require.NoError(t, err)
	assert.Equal(t, []gitlog.Change{{Status: gitlog.Renamed, Path: "new/move.txt", OldPath: "old/move.txt"}}, changes)
}

func Test_Diff_shouldReturnAddedModifiedDeleted_whenFilesChange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		head string
		want gitlog.Change
	}{
		{
			name: "added",
			head: "M 100644 inline old/new.txt\ndata 8\nnew-body\n",
			want: gitlog.Change{Status: gitlog.Added, Path: "old/new.txt", OldPath: ""},
		},
		{
			name: "modified",
			head: "M 100644 inline old/mod.txt\ndata 10\nafter-body\n",
			want: gitlog.Change{Status: gitlog.Modified, Path: "old/mod.txt", OldPath: ""},
		},
		{
			name: "type changed",
			head: "M 120000 inline old/mod.txt\ndata 8\ntarget.x\n",
			want: gitlog.Change{Status: gitlog.Modified, Path: "old/mod.txt", OldPath: ""},
		},
		{
			name: "deleted",
			head: "D old/del.txt\n",
			want: gitlog.Change{Status: gitlog.Deleted, Path: "old/del.txt", OldPath: ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			dir := newRepo(t, diffBaseCommit+diffHeadCommitPrefix+tt.head)
			base, head := diffRevs(t, dir)

			// when
			changes, err := gitlog.Diff(t.Context(), dir, base, head)

			// then
			require.NoError(t, err)
			assert.Equal(t, []gitlog.Change{tt.want}, changes)
		})
	}
}

func Test_Diff_shouldReturnEmpty_whenRevisionsAreEqual(t *testing.T) {
	t.Parallel()

	// given
	dir := newRepo(t, diffBaseCommit)
	head := headRev(t, dir)

	// when
	changes, err := gitlog.Diff(t.Context(), dir, head, head)

	// then
	require.NoError(t, err)
	assert.Equal(t, []gitlog.Change{}, changes)
}

func Test_Diff_shouldReturnPathRelativeToDir_whenDirIsSubdirectory(t *testing.T) {
	t.Parallel()

	// given
	dir := newRepo(t, diffBaseCommit+diffHeadCommitPrefix+"M 100644 inline old/mod.txt\ndata 10\nafter-body\n")
	base, head := diffRevs(t, dir)
	sub := filepath.Join(dir, "old")
	require.NoError(t, os.Mkdir(sub, 0o750))

	// when
	changes, err := gitlog.Diff(t.Context(), sub, base, head)

	// then
	require.NoError(t, err)
	assert.Equal(t, []gitlog.Change{{Status: gitlog.Modified, Path: "mod.txt", OldPath: ""}}, changes)
}

func Test_Diff_shouldReturnErrUnexpectedOutput_whenHeadDoesNotExist(t *testing.T) {
	t.Parallel()

	// given
	dir := newRepo(t, diffBaseCommit)
	base := headRev(t, dir)

	// when
	_, err := gitlog.Diff(t.Context(), dir, base, strings.Repeat("1", 40))

	// then
	require.ErrorIs(t, err, gitlog.ErrUnexpectedOutput)
}

func Test_ParseChanges_shouldReturnErrUnexpectedOutput_whenStatusIsUnknown(t *testing.T) {
	t.Parallel()

	// given
	tokens := []string{"X", "a.txt"}

	// when
	err := gitlog.ParseChanges(tokens)

	// then
	require.ErrorIs(t, err, gitlog.ErrUnexpectedOutput)
}

func Test_ParseChanges_shouldReturnErrUnexpectedOutput_whenPathIsMissing(t *testing.T) {
	t.Parallel()

	// given
	tokens := []string{"R100", "a.txt"}

	// when
	err := gitlog.ParseChanges(tokens)

	// then
	require.ErrorIs(t, err, gitlog.ErrUnexpectedOutput)
}

func Test_Diff_shouldReturnErrInvalidRevision_whenRevisionIsNotFullObjectName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		revs func(base, head string) (string, string)
	}{
		{name: "abbreviated head", revs: func(base, head string) (string, string) { return base, head[:7] }},
		{name: "abbreviated base", revs: func(base, head string) (string, string) { return base[:7], head }},
		{name: "branch name base", revs: func(_, head string) (string, string) { return "main", head }},
		{name: "head with newline", revs: func(base, head string) (string, string) { return base, head + "\n" + head }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			dir := newRepo(t, diffBaseCommit+diffHeadCommitPrefix+"D old/del.txt\n")
			base, head := tt.revs(diffRevs(t, dir))

			// when
			_, err := gitlog.Diff(t.Context(), dir, base, head)

			// then
			require.ErrorIs(t, err, gitlog.ErrInvalidRevision)
		})
	}
}
