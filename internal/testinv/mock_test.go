package testinv_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/repohealth/internal/testinv"
)

func countKind(f testinv.Func, kind string) int {
	n := 0

	for _, c := range f.Checks {
		if c.Kind == kind {
			n++
		}
	}

	return n
}

func Test_Go_shouldCountExpect_whenMockeryExpectIsChained(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_expect_chain_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.value", "EXPECT.value"}, kinds(got))
}

func Test_Go_shouldCountExpect_whenOnIsCalledWithMethodName(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_on_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.value", "EXPECT.value"}, kinds(got))
}

func Test_Go_shouldCountAnyArg_whenMockAnythingIsPassedToExpect(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_any_expect_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.any", "EXPECT.any", "EXPECT.value"}, kinds(got))
}

func Test_Go_shouldCountAnyArg_whenMockAnythingIsPassedToOn(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_any_on_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.any", "EXPECT.value"}, kinds(got))
}

func Test_Go_shouldCountTimes_whenOnceOrTimesIsChained(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_times_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 2, countKind(got, "Times"))
}

func Test_Go_shouldCountMaybe_whenMaybeIsChained(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_maybe_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 1, countKind(got, "Maybe"))
}

func Test_Go_shouldCountNewMock_whenConstructorTakesT(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_new_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"NewMock"}, kinds(got))
}

func Test_Go_shouldCountNewMock_whenUnexportedConstructorTakesT(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_new_unexported_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"NewMock"}, kinds(got))
}

func Test_Go_shouldCountBareMock_whenMockIsCompositeLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_bare_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"BareMock"}, kinds(got))
}

func Test_Go_shouldCountBareMock_whenUnexportedMockIsCompositeLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_bare_unexported_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"BareMock"}, kinds(got))
}

func Test_Go_shouldNotCountNewMock_whenConstructorDoesNotTakeT(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_new_nil_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 0, countKind(got, "NewMock"))
}

func Test_Go_shouldCountTimes_whenTwiceIsChained(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_twice_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 1, countKind(got, "Times"))
}

func Test_Go_shouldNotCountTimes_whenOnceHasArguments(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_once_args_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 0, countKind(got, "Times"))
}

func Test_Go_shouldNotCountExpect_whenOnMethodNameIsNotStringLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_on_variable_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, 0, countKind(got, "EXPECT"))
}

func Test_Go_shouldCountValueArg_whenMockMatchedByIsPassed(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_matchedby_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.value"}, kinds(got))
}

func Test_Go_shouldCountNewMock_whenConstructorIsGeneric(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_new_generic_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"NewMock"}, kinds(got))
}

func Test_Go_shouldCountBareMock_whenMockIsGenericCompositeLiteral(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_bare_generic_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"BareMock"}, kinds(got))
}

func Test_Go_shouldCountBareMock_whenMockIsCreatedWithNew(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_bare_new_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"BareMock"}, kinds(got))
}

func Test_Go_shouldCountExpect_whenMockedMethodIsNamedTimes(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_expect_times_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.value"}, kinds(got))
}

func Test_Go_shouldCountAnyArg_whenMockPackageIsAliased(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_any_alias_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.any"}, kinds(got))
}

func Test_Go_shouldCountValueArg_whenAnythingComesFromOtherPackage(t *testing.T) {
	t.Parallel()

	// given
	file := "svc/mock_any_other_test.go"

	// when
	got := single(t, file)

	// then
	assert.Equal(t, []string{"EXPECT", "EXPECT.value"}, kinds(got))
}
