package testinv_test

import (
	"fmt"
	"go/scanner"
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/testinv"
)

const (
	testdataDir = "testdata"
	svcDir      = "svc"
)

func testConfig() config.Config {
	return config.Config{
		Root:           "/repo",
		Version:        1,
		Areas:          []config.Area{{Name: "svc", Paths: []string{svcDir}}},
		Groups:         nil,
		Exclude:        []string{"svc/gen/**"},
		StablePackages: nil,
	}
}

func inventory(t *testing.T, files ...string) ([]testinv.Func, error) {
	t.Helper()

	got, err := testinv.Go(os.DirFS(testdataDir), testConfig(), files)
	if err != nil {
		return nil, fmt.Errorf("inventory %v: %w", files, err)
	}

	return got, nil
}

func single(t *testing.T, file string) testinv.Func {
	t.Helper()

	got, err := inventory(t, file)
	require.NoError(t, err)
	require.Len(t, got, 1)

	return got[0]
}

func expectedOf(t *testing.T, file string) string {
	t.Helper()

	got := single(t, file)
	require.Len(t, got.Checks, 1)

	return got.Checks[0].Expected
}

func kinds(f testinv.Func) []string {
	out := make([]string, 0, len(f.Checks))
	for _, c := range f.Checks {
		out = append(out, c.Kind)
	}

	return out
}

func Test_Go_shouldCountTestifyCallsByFunctionName_whenAssertAndRequireAreMixed(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mixed_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"Equal", "Equal", "ErrorIs"}, kinds(got[0]))
}

func Test_Go_shouldUseSameKind_whenFormatVariantIsCalled(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/format_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"Equal"}, kinds(got[0]))
}

func Test_Go_shouldCountAliasedImport_whenTestifyIsImportedUnderAnotherName(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/alias_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"Equal", "NoError"}, kinds(got[0]))
}

func Test_Go_shouldNotCount_whenAssertPackageIsNotTestify(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/foreign_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Checks)
}

func Test_Go_shouldCountTFail_whenReceiverIsTestingTParameter(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/tparam_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"t.Fail", "t.Fail", "t.Fail", "t.Fail"}, kinds(got[0]))
}

func Test_Go_shouldCountTFail_whenReceiverIsInsideTRun(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/trun_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"t.Fail"}, kinds(got[0]))
}

func Test_Go_shouldCountTFail_whenReceiverIsTestingTB(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/tb_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"t.Fail"}, kinds(got[0]))
}

func Test_Go_shouldNotCountTFail_whenReceiverIsNotTestingT(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/other_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Checks)
}

func Test_Go_shouldCountAssertExpectations_whenMockVerifiesCalls(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"AssertExpectations"}, kinds(got[0]))
}

func Test_Go_shouldCountMockVerification_whenVerifyMethodIsCalled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		fn   string
		want string
	}{
		{name: "called", fn: "calledCheck", want: "AssertCalled"},
		{name: "not called", fn: "notCalledCheck", want: "AssertNotCalled"},
		{name: "number of calls", fn: "numberOfCallsCheck", want: "AssertNumberOfCalls"},
		{name: "for objects", fn: "forObjectsCheck", want: "AssertExpectationsForObjects"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			file := "svc/mockverify_test.go"

			// when
			got := kindsByName(t, file)

			// then
			assert.Equal(t, []string{tt.want}, got[tt.fn])
		})
	}
}

func kindsByName(t *testing.T, file string) map[string][]string {
	t.Helper()

	got, err := inventory(t, file)
	require.NoError(t, err)

	out := map[string][]string{}
	for _, f := range got {
		out[f.Name] = kinds(f)
	}

	return out
}

func Test_Go_shouldCountSkips_whenSkipSkipfAndSkipNowAreCalled(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/skips_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 3, got[0].Skips)
}

func Test_Go_shouldRecordBuildConstraint_whenFileHasGoBuildLine(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/build_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "medium", got[0].Build)
}

func testFlags(t *testing.T) map[string]bool {
	t.Helper()

	got, err := inventory(t, "svc/names_test.go")
	require.NoError(t, err)

	flags := map[string]bool{}
	for _, f := range got {
		flags[f.Name] = f.Test
	}

	return flags
}

func Test_Go_shouldMarkAsTest_whenFuncIsTestXxxWithTestingTPtr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "Test_Foo"},
		{name: "TestFoo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			flags := testFlags(t)

			// when
			isTest, ok := flags[tt.name]

			// then
			require.True(t, ok, "function %s missing from inventory", tt.name)
			assert.True(t, isTest)
		})
	}
}

func Test_Go_shouldNotMarkAsTest_whenFuncIsNotTestXxx(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "Testfoo"},
		{name: "TestMain"},
		{name: "TestTwo"},
		{name: "TestTB"},
		{name: "helper"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			flags := testFlags(t)

			// when
			isTest, ok := flags[tt.name]

			// then
			require.True(t, ok, "function %s missing from inventory", tt.name)
			assert.False(t, isTest)
		})
	}
}

func Test_Go_shouldReturnError_whenFileCannotBeRead(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/missing_test.go"

	// when
	_, err := inventory(t, file)

	// then
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func Test_Go_shouldCountTFail_whenTestingIsImportedUnderAlias(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/tt_alias_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"t.Fail"}, kinds(got))
}

func Test_Go_shouldSkipFile_whenFileIsGenerated(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/generated_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_Go_shouldSkipFile_whenExcludePatternMatches(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/gen/excluded_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_Go_shouldReturnError_whenFileDoesNotParse(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/broken_test.go"

	// when
	_, err := inventory(t, file)

	// then
	var parseErr scanner.ErrorList
	require.ErrorAs(t, err, &parseErr)
}

func Test_Go_shouldBuildKeyFromDirPkgAndName_whenFileIsExternalTestPackage(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/external_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "svc/ext_test.Test_External", got[0].Key())
}

func Test_Go_shouldQualifyMethodName_whenFuncHasReceiver(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/methods_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"(aMocks).newCommand", "(*bMocks).newCommand"}, names(got))
}

func Test_Go_shouldSortFuncsByFileAndLine_whenFilesAreGivenOutOfOrder(t *testing.T) {
	t.Parallel()

	// given
	files := []string{"svc/second_test.go", "svc/first_test.go"}

	// when
	got, err := inventory(t, files...)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"first", "alpha", "beta"}, names(got))
}

func names(funcs []testinv.Func) []string {
	out := make([]string, 0, len(funcs))
	for _, f := range funcs {
		out = append(out, f.Name)
	}

	return out
}
