package testinv_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Go_shouldRecordExpectedArg_whenEqualIsCalled(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_equal_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Equal(t, "http.StatusOK", got)
}

func Test_Go_shouldRecordSameExpected_whenOnlyLineBreaksDiffer(t *testing.T) {
	t.Parallel()

	// given
	oneLine := expectedOf(t, "svc/expected_oneline_test.go")

	// when
	multiLine := expectedOf(t, "svc/expected_multiline_test.go")

	// then
	assert.Equal(t, oneLine, multiLine)
}

func Test_Go_shouldRecordSameExpected_whenClosureBodyIsOneLineOrMultiLine(t *testing.T) {
	t.Parallel()

	// given
	oneLine := expectedOf(t, "svc/expected_closure_oneline_test.go")

	// when
	multiLine := expectedOf(t, "svc/expected_closure_multiline_test.go")

	// then
	assert.Equal(t, oneLine, multiLine)
}

func Test_Go_shouldSeparateWords_whenExpectedHasKeywords(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_closure_oneline_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Equal(t, "func()int{x:=1 return x}()", got)
}

func Test_Go_shouldRecordSameExpected_whenTrailingCommaPrecedesBracket(t *testing.T) {
	t.Parallel()

	// given
	oneLine := expectedOf(t, "svc/expected_bracket_a_test.go")

	// when
	multiLine := expectedOf(t, "svc/expected_bracket_b_test.go")

	// then
	assert.Equal(t, oneLine, multiLine)
}

func Test_Go_shouldRecordSameExpected_whenOnlyCommentsDiffer(t *testing.T) {
	t.Parallel()

	// given
	plain := expectedOf(t, "svc/expected_oneline_test.go")

	// when
	commented := expectedOf(t, "svc/expected_comment_test.go")

	// then
	assert.Equal(t, plain, commented)
}

func Test_Go_shouldRecordExpectedArgAtThirdPosition_whenLenIsCalled(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_len_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Equal(t, "3", got)
}

func Test_Go_shouldRecordExpectedArgAtThirdPosition_whenContainsIsCalled(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_contains_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Equal(t, `"x"`, got)
}

func Test_Go_shouldRecordExpectedArg_whenErrorIsIsCalled(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_errorsis_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Equal(t, "domain.ErrNotFound", got)
}

func Test_Go_shouldKeepIdentifiers_whenExpectedArgIsLocalVariable(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_local_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Equal(t, "want", got)
}

func Test_Go_shouldLeaveExpectedEmpty_whenFunctionHasNoExpectedArg(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_none_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Empty(t, got)
}

func Test_Go_shouldLeaveExpectedEmpty_whenCallHasTooFewArgs(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/expected_short_test.go"

	// when
	got := expectedOf(t, file)

	// then
	assert.Empty(t, got)
}
