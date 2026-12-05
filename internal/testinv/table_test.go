package testinv_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/repohealth/internal/testinv"
)

func byName(t *testing.T, funcs []testinv.Func, name string) testinv.Func {
	t.Helper()

	for _, f := range funcs {
		if f.Name == name {
			return f
		}
	}

	require.FailNow(t, "function missing from inventory", name)

	return testinv.Func{}
}

func Test_Go_shouldNotCountTableRows_whenClosureReturnsSliceLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/closure_return_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 0, got.Cases)
}

func Test_Go_shouldNotRecordTableWantField_whenClosureReturnsSliceLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/closure_return_test.go"

	// when
	got := single(t, file)

	// then
	assert.Empty(t, got.Expected)
}

func Test_Go_shouldCountEachTable_whenSubtestsDeclareSameTableName(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_subtests_same_name_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 5, got.Cases)
}

func Test_Go_shouldCountReassignedTable_whenTableNameIsReused(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_reassigned_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 3, got.Cases)
}

func Test_Go_shouldNotCountPackageTable_whenLocalNonLiteralShadowsIt(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_shadowed_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	assert.Equal(t, 0, byName(t, got, "Test_Shadowed").Cases)
}

func Test_Go_shouldCountAppendedRows_whenTableIsBuiltWithAppend(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_append_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	assert.Equal(t, 3, byName(t, got, "Test_Append").Cases)
}

func Test_Go_shouldRecordTableWantField_whenTableIsBuiltWithAppend(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_append_test.go"

	// when
	got, err := inventory(t, file)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"want=1", "want=2", "want=3"}, byName(t, got, "Test_Append").Expected)
}

func Test_Go_shouldCountTableRows_whenLocalVarDeclaresTable(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_local_var_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 2, got.Cases)
}

func Test_Go_shouldCountTableOnce_whenSameTableIsRangedTwice(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_twice_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 2, got.Cases)
}

func Test_Go_shouldRecordTableWantField_whenMapValueIsUnkeyed(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/unkeyed_map_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"want=3"}, got.Expected)
}

func Test_Go_shouldRecordTableWantField_whenRowHasExplicitType(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/unkeyed_explicit_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"want=4"}, got.Expected)
}

func Test_Go_shouldCountTableRows_whenHelperReturnsTableLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/helper_table_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 2, got.Cases)
}

func Test_Go_shouldRecordTableWantField_whenHelperReturnsTableLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/helper_table_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{`wantErr="x"`, `wantErr="y"`}, got.Expected)
}

func Test_Go_shouldRecordTableWantField_whenRowIsUnkeyed(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/unkeyed_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"want=1"}, got.Expected)
}

func Test_Go_shouldRecordTableWantField_whenRowIsUnkeyedWithNamedStructType(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/unkeyed_named_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"want=2"}, got.Expected)
}

func Test_Go_shouldReturnEmptyExpected_whenFuncHasNoExpectedValues(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/run_literal_test.go"

	// when
	got := single(t, file)

	// then
	assert.NotNil(t, got.Expected)
	assert.Empty(t, got.Expected)
}

func Test_Go_shouldCountTableRows_whenSliceLiteralIsRanged(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_slice_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 3, got.Cases)
}

func Test_Go_shouldCountTableRows_whenLocalTableVarIsRanged(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_local_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 2, got.Cases)
}

func Test_Go_shouldCountTableRows_whenMapLiteralIsRanged(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_map_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 4, got.Cases)
}

func Test_Go_shouldCountTableRows_whenTableIsPackageLevelVar(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_pkg_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 2, got.Cases)
}

func Test_Go_shouldRecordRunName_whenNameIsStringLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/run_literal_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"empty"}, got.Runs)
}

func Test_Go_shouldNotRecordRunName_whenNameIsVariable(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/run_variable_test.go"

	// when
	got := single(t, file)

	// then
	assert.NotNil(t, got.Runs)
	assert.Empty(t, got.Runs)
}

func Test_Go_shouldRecordTableWantField_whenFieldStartsWithWantOrExpect(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/want_field_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"wantStatus=200", `ExpectBody="x"`}, got.Expected)
}

func Test_Go_shouldCountBothTables_whenClosureDeclaresSameNamedTable(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_obj_scope_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 3, got.Cases)
}

func Test_Go_shouldCountRowsOnce_whenAppendChainReusesLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_append_dedupe_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 3, got.Cases)
}

func Test_Go_shouldListExpectedOnce_whenAppendChainReusesLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_append_dedupe_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"want=1", "want=2", "want=3"}, got.Expected)
}

func Test_Go_shouldCountAppendedRow_whenPackageTableAppendsToItself(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/table_self_ref_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 1, got.Cases)
}
