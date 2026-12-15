package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/cli"
	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/ratchet"
)

const (
	ratchetYAML = configYAML +
		"ratchet: {cognitThreshold: 14, goLineThreshold: 500, tsLineThreshold: 400, coverageFloor: 80, approvers: [alice]}\n"
	approverActor = "alice"
	prHeadRev     = "feedfacefeedfacefeedfacefeedfacefeedface"
	baseExcluded  = 1
	headExcluded  = 5
)

type compareFixture struct {
	repo      string
	rev       string
	base      string
	head      string
	rules     string
	headRules string
}

func writeMeasurement(t *testing.T, dir, name string, m ratchet.Measurement) string {
	t.Helper()

	data, err := json.Marshal(m)
	require.NoError(t, err)

	p := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(p, data, 0o600))

	return p
}

func newCompareFixture(t *testing.T, rulesYAML string) compareFixture {
	t.Helper()

	repo := newGoRepo(t, nil)
	rev := runGit(t, repo, "rev-parse", "HEAD")
	dir := t.TempDir()
	rules := filepath.Join(dir, "rules.yml")
	require.NoError(t, os.WriteFile(rules, []byte(rulesYAML), 0o600))

	return compareFixture{
		repo:      repo,
		rev:       rev,
		base:      writeMeasurement(t, dir, "base.json", ratchet.Measurement{Rev: rev, ExcludedLines: baseExcluded}),
		head:      writeMeasurement(t, dir, "head.json", ratchet.Measurement{Rev: rev, ExcludedLines: headExcluded}),
		rules:     rules,
		headRules: rules,
	}
}

func (f compareFixture) args(extra ...string) []string {
	return append([]string{
		"compare", "-base", f.base, "-head", f.head, "-rules", f.rules, "-head-rules", f.headRules, "-repo", f.repo,
	}, extra...)
}

func runCompareCmd(t *testing.T, args []string) (string, error) {
	t.Helper()

	stdout := &bytes.Buffer{}
	err := cli.RunAt(t.Context(), takenAt, "v", args, stdout, &bytes.Buffer{})

	return stdout.String(), err
}

func readSummary(t *testing.T, name string) string {
	t.Helper()

	dir, err := os.OpenRoot(filepath.Dir(name))
	require.NoError(t, err)

	defer func() { require.NoError(t, dir.Close()) }()

	data, err := dir.ReadFile(filepath.Base(name))
	require.NoError(t, err)

	return string(data)
}

func writeRulesFile(t *testing.T, content string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "head-rules.yml")
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))

	return p
}

func Test_runCompare_shouldReturnErrWorse_whenFindingExists(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.ErrorIs(t, err, cli.ErrWorse)
}

func Test_runCompare_shouldWriteErrorAnnotation_whenFindingExists(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)

	// when
	out, _ := runCompareCmd(t, f.args())

	// then
	assert.Equal(t, "::error title=ratchet::excluded: 1 -> 5\n", out)
}

func Test_runCompare_shouldSucceed_whenFindingIsAllowed(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)

	// when
	_, err := runCompareCmd(t, f.args("-actor", approverActor, "-attempt", "2", "-labels", " other , ,"+ratchet.AllowLabel))

	// then
	require.NoError(t, err)
}

func Test_runCompare_shouldWriteWarningAnnotation_whenFindingIsAllowed(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)

	// when
	out, _ := runCompareCmd(t, f.args("-actor", approverActor, "-attempt", "2", "-labels", ratchet.AllowLabel))

	// then
	assert.Equal(t, "::warning title=ratchet::excluded: 1 -> 5\n", out)
}

func Test_runCompare_shouldWriteAllowedColumn_whenFindingIsAllowed(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	summary := filepath.Join(t.TempDir(), "summary.md")

	// when
	_, err := runCompareCmd(t, f.args("-actor", approverActor, "-attempt", "2", "-labels", ratchet.AllowLabel, "-summary", summary))

	// then
	require.NoError(t, err)
	assert.Contains(t, readSummary(t, summary), "| excluded |  |  | 1 | 5 | yes |\n")
}

func Test_runCompare_shouldReturnErrWorse_whenApprovalLacksOneCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		extra []string
	}{
		{"first attempt", []string{"-actor", approverActor, "-attempt", "1", "-labels", ratchet.AllowLabel}},
		{"attempt omitted", []string{"-actor", approverActor, "-labels", ratchet.AllowLabel}},
		{"label missing", []string{"-actor", approverActor, "-attempt", "2", "-labels", "other"}},
		{"actor is not an approver", []string{"-actor", "mallory", "-attempt", "2", "-labels", ratchet.AllowLabel}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			f := newCompareFixture(t, ratchetYAML)

			// when
			_, err := runCompareCmd(t, f.args(tt.extra...))

			// then
			require.ErrorIs(t, err, cli.ErrWorse)
		})
	}
}

func Test_runCompare_shouldReturnErrWorse_whenActorIsApproverOnlyInHeadRules(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.headRules = writeRulesFile(t, strings.Replace(ratchetYAML, "approvers: [alice]", "approvers: [alice, mallory]", 1))

	// when
	_, err := runCompareCmd(t, f.args("-actor", "mallory", "-attempt", "2", "-labels", ratchet.AllowLabel))

	// then
	require.ErrorIs(t, err, cli.ErrWorse)
}

func Test_runCompare_shouldFail_whenApprovedButMeasurementJSONIsBroken(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = filepath.Join(t.TempDir(), "broken.json")
	require.NoError(t, os.WriteFile(f.head, []byte("{"), 0o600))

	// when
	_, err := runCompareCmd(t, f.args("-actor", approverActor, "-attempt", "2", "-labels", ratchet.AllowLabel))

	// then
	var syntaxErr *json.SyntaxError
	require.ErrorAs(t, err, &syntaxErr)
}

func Test_runCompare_shouldWriteConfigAnnotation_whenHeadRulesAddApprover(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = f.base
	f.headRules = writeRulesFile(t, strings.Replace(ratchetYAML, "approvers: [alice]", "approvers: [alice, mallory]", 1))

	// when
	out, _ := runCompareCmd(t, f.args())

	// then
	assert.Equal(t, "::error title=ratchet::config ratchet.approvers: mallory\n", out)
}

func Test_runCompare_shouldSucceed_whenHeadRulesTightenThreshold(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = f.base
	f.headRules = writeRulesFile(t, strings.Replace(ratchetYAML, "cognitThreshold: 14", "cognitThreshold: 13", 1))

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.NoError(t, err)
}

func Test_runCompare_shouldSucceed_whenBaseHasNoRatchet(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, configYAML)

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.NoError(t, err)
}

func Test_runCompare_shouldPrintNotice_whenBaseHasNoRatchet(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, configYAML)

	// when
	out, _ := runCompareCmd(t, f.args())

	// then
	assert.Equal(t, "::notice title=ratchet::Not judged: the base rules have no ratchet section.\n", out)
}

func Test_runCompare_shouldSucceed_whenHeadIsNotWorse(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = f.base

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.NoError(t, err)
}

func Test_runCompare_shouldWriteNothing_whenHeadIsNotWorse(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = f.base

	// when
	out, _ := runCompareCmd(t, f.args())

	// then
	assert.Empty(t, out)
}

func Test_runCompare_shouldAppendSummary_whenSummaryFileExists(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	summary := filepath.Join(t.TempDir(), "summary.md")
	require.NoError(t, os.WriteFile(summary, []byte("existing\n"), 0o600))

	// when
	_, _ = runCompareCmd(t, f.args("-summary", summary))

	// then
	assert.Contains(t, readSummary(t, summary), "existing\n## Health ratchet")
}

func Test_runCompare_shouldCreateSummary_whenSummaryFileIsMissing(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	summary := filepath.Join(t.TempDir(), "summary.md")

	// when
	_, _ = runCompareCmd(t, f.args("-summary", summary, "-pr-head", prHeadRev))

	// then
	assert.Contains(t, readSummary(t, summary), "`"+prHeadRev+"`")
}

func Test_runCompare_shouldShowHeadRev_whenPRHeadIsOmitted(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	summary := filepath.Join(t.TempDir(), "summary.md")

	// when
	_, _ = runCompareCmd(t, f.args("-summary", summary))

	// then
	assert.Contains(t, readSummary(t, summary), "`"+f.rev+"`")
}

func Test_runCompare_shouldFail_whenRequiredFlagIsMissing(t *testing.T) {
	t.Parallel()

	tests := []string{"-base", "-head", "-rules", "-head-rules"}

	for _, omitted := range tests {
		t.Run(omitted, func(t *testing.T) {
			t.Parallel()

			// given
			f := newCompareFixture(t, ratchetYAML)
			values := map[string]string{"-base": f.base, "-head": f.head, "-rules": f.rules, "-head-rules": f.headRules}
			args := []string{"compare"}

			for name, value := range values {
				if name != omitted {
					args = append(args, name, value)
				}
			}

			// when
			_, err := runCompareCmd(t, args)

			// then
			require.ErrorIs(t, err, cli.ErrUsage)
		})
	}
}

func Test_runCompare_shouldReturnErrUsage_whenPRHeadIsInvalid(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)

	// when
	_, err := runCompareCmd(t, f.args("-pr-head", "abc`\n# x"))

	// then
	require.ErrorIs(t, err, cli.ErrUsage)
}

func Test_runCompare_shouldReturnErrWorse_whenHeadRulesLoosenThreshold(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = f.base
	f.headRules = writeRulesFile(t, strings.Replace(ratchetYAML, "cognitThreshold: 14", "cognitThreshold: 15", 1))

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.ErrorIs(t, err, cli.ErrWorse)
}

func Test_runCompare_shouldWriteConfigAnnotation_whenHeadRulesLoosenThreshold(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = f.base
	f.headRules = writeRulesFile(t, strings.Replace(ratchetYAML, "cognitThreshold: 14", "cognitThreshold: 15", 1))

	// when
	out, _ := runCompareCmd(t, f.args())

	// then
	assert.Equal(t, "::error title=ratchet::config ratchet.cognitThreshold: 14 -> 15\n", out)
}

func Test_runCompare_shouldFail_whenMeasurementJSONIsBroken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(f *compareFixture, broken string)
	}{
		{"base", func(f *compareFixture, broken string) { f.base = broken }},
		{"head", func(f *compareFixture, broken string) { f.head = broken }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			f := newCompareFixture(t, ratchetYAML)
			broken := filepath.Join(t.TempDir(), "broken.json")
			require.NoError(t, os.WriteFile(broken, []byte("{"), 0o600))
			tt.mutate(&f, broken)

			// when
			_, err := runCompareCmd(t, f.args())

			// then
			var syntaxErr *json.SyntaxError
			require.ErrorAs(t, err, &syntaxErr)
		})
	}
}

func Test_runCompare_shouldFail_whenSummaryDirectoryIsMissing(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	summary := filepath.Join(t.TempDir(), "none", "summary.md")

	// when
	_, err := runCompareCmd(t, f.args("-summary", summary))

	// then
	require.ErrorIs(t, err, os.ErrNotExist)
}

func Test_runCompare_shouldFail_whenRevIsNotFullObjectName(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.head = writeMeasurement(t, t.TempDir(), "head.json", ratchet.Measurement{Rev: "main"})

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.ErrorIs(t, err, gitlog.ErrInvalidRevision)
}

func Test_runCompare_shouldFail_whenMeasurementFileIsMissing(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, ratchetYAML)
	f.base = filepath.Join(t.TempDir(), "none.json")

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.ErrorIs(t, err, os.ErrNotExist)
}

func Test_runCompare_shouldFail_whenRulesFileIsMissing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(f *compareFixture, missing string)
	}{
		{"rules", func(f *compareFixture, missing string) { f.rules = missing }},
		{"head-rules", func(f *compareFixture, missing string) { f.headRules = missing }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			f := newCompareFixture(t, ratchetYAML)
			tt.mutate(&f, filepath.Join(t.TempDir(), config.FileName))

			// when
			_, err := runCompareCmd(t, f.args())

			// then
			require.ErrorIs(t, err, os.ErrNotExist)
		})
	}
}

func Test_runCompare_shouldSucceed_whenBaseHasNoRatchetAndRepoIsNotGit(t *testing.T) {
	t.Parallel()

	// given
	f := newCompareFixture(t, configYAML)
	f.repo = t.TempDir()

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.NoError(t, err)
}

const (
	nestedGoFormat = "package a\n\nfunc F(x int) int {\n\tif x > 0 {\n\t\tif x > 1 {\n\t\t\tif x > 2 {\n\t\t\t\tif x > 3 {\n\t\t\t\t\tif %s {\n" +
		"\t\t\t\t\t\treturn 1\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\n\treturn 0\n}\n"
	cognit15Cond = "x > 4"
	cognit16Cond = "x > 4 && x < 9"
)

func measureAt(t *testing.T, root, out string) {
	t.Helper()

	args := []string{"measure", "-root", root, "-rules", filepath.Join(root, config.FileName), "-out", out}
	require.NoError(t, cli.RunAt(t.Context(), takenAt, "v", args, &bytes.Buffer{}, &bytes.Buffer{}))
}

// newMeasuredRevisionsFixture measures two real commits (cognit 15, then 16) with the measure command.
func newMeasuredRevisionsFixture(t *testing.T) compareFixture {
	t.Helper()

	repo := newGoRepo(t, map[string]string{
		"a/x.go":        fmt.Sprintf(nestedGoFormat, cognit15Cond),
		config.FileName: ratchetYAML,
	})
	baseRev := runGit(t, repo, "rev-parse", "HEAD")
	baseTree := filepath.Join(t.TempDir(), "base")
	runGit(t, repo, "worktree", "add", "--detach", baseTree, baseRev)

	writeRepoFile(t, repo, "a/x.go", fmt.Sprintf(nestedGoFormat, cognit16Cond))
	commitAll(t, repo)

	dir := t.TempDir()
	base, head := filepath.Join(dir, "base.json"), filepath.Join(dir, "head.json")
	measureAt(t, baseTree, base)
	measureAt(t, repo, head)

	rules := filepath.Join(repo, config.FileName)

	return compareFixture{
		repo: repo, rev: runGit(t, repo, "rev-parse", "HEAD"), base: base, head: head, rules: rules, headRules: rules,
	}
}

func Test_runCompare_shouldReturnErrWorse_whenMeasuredRevisionRaisesCognit(t *testing.T) {
	t.Parallel()

	// given
	f := newMeasuredRevisionsFixture(t)

	// when
	_, err := runCompareCmd(t, f.args())

	// then
	require.ErrorIs(t, err, cli.ErrWorse)
}

func Test_runCompare_shouldWriteCognitAnnotation_whenMeasuredRevisionRaisesCognit(t *testing.T) {
	t.Parallel()

	// given
	f := newMeasuredRevisionsFixture(t)

	// when
	out, _ := runCompareCmd(t, f.args())

	// then
	assert.Equal(t, "::error title=ratchet::cognit a: 1 -> 2\n", out)
}
