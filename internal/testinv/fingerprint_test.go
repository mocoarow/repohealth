package testinv_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fingerprintPair(t *testing.T, fileA, fileB string) (string, string) {
	t.Helper()

	got, err := inventory(t, fileA, fileB)
	require.NoError(t, err)
	require.Len(t, got, 2)

	require.NotEmpty(t, got[0].Fingerprint)
	require.NotEmpty(t, got[1].Fingerprint)

	return got[0].Fingerprint, got[1].Fingerprint
}

func Test_Go_shouldGiveSameFingerprint_whenOnlyFunctionAndLocalNamesDiffer(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_base_test.go", "svc/fp_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveDifferentFingerprint_whenAssertionFunctionDiffers(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_base_test.go", "svc/fp_assertion_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.NotEqual(t, a, b)
}

func Test_Go_shouldGiveDifferentFingerprint_whenSelectorConstantDiffers(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_base_test.go", "svc/fp_selector_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.NotEqual(t, a, b)
}

func Test_Go_shouldGiveDifferentFingerprint_whenLiteralDiffers(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_base_test.go", "svc/fp_literal_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.NotEqual(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenFuncLiteralIsSplitAcrossLines(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_oneline_lit_test.go", "svc/fp_multiline_lit_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveDifferentFingerprint_whenRawStringBlankLineDiffers(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_raw_blank_test.go", "svc/fp_raw_plain_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.NotEqual(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenLocalConstOrLabelIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_const_label_test.go", "svc/fp_const_label_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenStructLiteralFieldValueIsLocalRenamed(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_struct_value_test.go", "svc/fp_struct_value_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenClosureParamOrRangeVarIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_closure_test.go", "svc/fp_closure_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveDifferentFingerprint_whenStructFieldNameDiffers(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_struct_field_test.go", "svc/fp_struct_field_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.NotEqual(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenMapKeyLocalIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_map_key_test.go", "svc/fp_map_key_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveDifferentFingerprint_whenOuterNameMatchesRenamedLocal(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_outer_name_test.go", "svc/fp_outer_local_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.NotEqual(t, a, b)
}

func Test_Go_shouldGiveDifferentFingerprint_whenStatementBoundaryDiffers(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_boundary_split_test.go", "svc/fp_boundary_call_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.NotEqual(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenRecursiveFunctionIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_recursive_test.go", "svc/fp_recursive_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenStructKeyMatchesRenamedLocal(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_key_plain_test.go", "svc/fp_key_same_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenTypeSwitchVariableIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_guard_test.go", "svc/fp_guard_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenMapKeyIsFromUnreadPackage(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_unread_key_test.go", "svc/fp_unread_key_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenStructFieldFuncIsCalled(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_field_call_test.go", "svc/fp_field_call_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenGenericTypeArgIsUnresolved(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_generic_test.go", "svc/fp_generic_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenElidedInnerMapKeyLocalIsRenamed(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_elided_map_test.go", "svc/fp_elided_map_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenFuncLiteralInUnreadPositionUsesParam(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_unread_lit_test.go", "svc/fp_unread_lit_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenSelectedMemberMatchesRenamedLocal(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_sel_test.go", "svc/fp_sel_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}

func Test_Go_shouldGiveSameFingerprint_whenUncheckedLiteralDeclaresStructWithLocalFieldName(t *testing.T) {
	t.Parallel()

	// given
	fileA, fileB := "svc/fp_unchecked_struct_test.go", "svc/fp_unchecked_struct_renamed_test.go"

	// when
	a, b := fingerprintPair(t, fileA, fileB)

	// then
	assert.Equal(t, a, b)
}
