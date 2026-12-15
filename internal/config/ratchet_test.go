package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/config"
)

const ratchetYAML = `ratchet:
  cognitThreshold: 14
  goLineThreshold: 900
  tsLineThreshold: 700
  coverageFloor: 82.5
  coverageExempt: ["tools/**"]
  approvers: [alice, bob]
`

const invalidExemptYAML = `ratchet:
  cognitThreshold: 14
  goLineThreshold: 900
  tsLineThreshold: 700
  coverageExempt: ["tools/["]
`

func wantRatchet() *config.Ratchet {
	return &config.Ratchet{
		CognitThreshold: 14,
		GoLineThreshold: 900,
		TSLineThreshold: 700,
		CoverageFloor:   82.5,
		CoverageExempt:  []string{"tools/**"},
		Approvers:       []string{"alice", "bob"},
	}
}

func Test_LoadRules_shouldReturnRatchet_whenSectionExists(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+ratchetYAML, "auth", "web")

	// when
	rules, err := config.LoadRules(path)

	// then
	require.NoError(t, err)
	assert.Equal(t, wantRatchet(), rules.Ratchet)
}

func Test_LoadRules_shouldReadTestWeakening_whenRatchetSetsIt(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+ratchetYAML+"  testWeakening: true\n", "auth", "web")

	// when
	rules, err := config.LoadRules(path)

	// then
	require.NoError(t, err)
	assert.True(t, rules.Ratchet.TestWeakening)
}

func Test_LoadRules_shouldReturnExclude_whenExcludeExists(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+"exclude: [\"**/*_mock.go\"]\n", "auth", "web")

	// when
	rules, err := config.LoadRules(path)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"**/*_mock.go"}, rules.Exclude)
}

func Test_LoadRules_shouldReturnNilRatchet_whenSectionIsMissing(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas, "auth", "web")

	// when
	rules, err := config.LoadRules(path)

	// then
	require.NoError(t, err)
	assert.Nil(t, rules.Ratchet)
}

func Test_LoadRules_shouldLoad_whenAreaPathDoesNotExist(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+ratchetYAML)

	// when
	rules, err := config.LoadRules(path)

	// then
	require.NoError(t, err)
	assert.Equal(t, wantRatchet(), rules.Ratchet)
}

func Test_LoadRules_shouldReturnErrInvalidPattern_whenCoverageExemptIsInvalid(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+invalidExemptYAML, "auth", "web")

	// when
	_, err := config.LoadRules(path)

	// then
	require.ErrorIs(t, err, config.ErrInvalidPattern)
}

func Test_Load_shouldReturnErrInvalidPattern_whenCoverageExemptIsInvalid(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+invalidExemptYAML, "auth", "web")

	// when
	_, err := config.Load(path)

	// then
	require.ErrorIs(t, err, config.ErrInvalidPattern)
}

func Test_LoadRules_shouldReturnErrInvalidField_whenThresholdIsMissing(t *testing.T) {
	t.Parallel()

	// given
	yml := twoAreas + "ratchet:\n  goLineThreshold: 900\n  tsLineThreshold: 700\n"
	path := writeRepo(t, yml, "auth", "web")

	// when
	_, err := config.LoadRules(path)

	// then
	require.ErrorIs(t, err, config.ErrInvalidField)
}

func Test_LoadRules_shouldLoad_whenApproversIsOmittedOrEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		yml  string
	}{
		{"omitted", "ratchet:\n  cognitThreshold: 14\n  goLineThreshold: 900\n  tsLineThreshold: 700\n"},
		{"empty", "ratchet:\n  cognitThreshold: 14\n  goLineThreshold: 900\n  tsLineThreshold: 700\n  approvers: []\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			path := writeRepo(t, twoAreas+tt.yml, "auth", "web")

			// when
			_, err := config.LoadRules(path)

			// then
			require.NoError(t, err)
		})
	}
}

func Test_LoadRules_shouldReturnErrInvalidField_whenApproverIsEmptyString(t *testing.T) {
	t.Parallel()

	// given
	yml := twoAreas + "ratchet:\n  cognitThreshold: 14\n  goLineThreshold: 900\n  tsLineThreshold: 700\n  approvers: [alice, \"\"]\n"
	path := writeRepo(t, yml, "auth", "web")

	// when
	_, err := config.LoadRules(path)

	// then
	require.ErrorIs(t, err, config.ErrInvalidField)
}

func Test_LoadRules_shouldReturnErrParse_whenUnknownKeyExists(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+"unknown: 1\n", "auth", "web")

	// when
	_, err := config.LoadRules(path)

	// then
	require.ErrorIs(t, err, config.ErrParse)
}

func Test_Load_shouldReturnRatchet_whenSectionExists(t *testing.T) {
	t.Parallel()

	// given
	path := writeRepo(t, twoAreas+ratchetYAML, "auth", "web")

	// when
	cfg, err := config.Load(path)

	// then
	require.NoError(t, err)
	assert.Equal(t, wantRatchet(), cfg.Ratchet)
}

func Test_Ratchet_Exempt_shouldReturnTrue_whenDirMatchesPattern(t *testing.T) {
	t.Parallel()

	// given
	r := config.Ratchet{CoverageExempt: []string{"tools/**"}}

	// when
	got := r.Exempt("tools/gen")

	// then
	assert.True(t, got)
}

func Test_Ratchet_Exempt_shouldReturnFalse_whenDirDoesNotMatch(t *testing.T) {
	t.Parallel()

	// given
	r := config.Ratchet{CoverageExempt: []string{"tools/**"}}

	// when
	got := r.Exempt("auth/domain")

	// then
	assert.False(t, got)
}
