package testinv

// Kinds of Check that the ratchet ranks or that the inventory names itself; other testify assertions keep their
// function name as Kind. A testify Kind drops the trailing f, so assert and require share it.
const (
	KindEqual         = "Equal"
	KindEqualValues   = "EqualValues"
	KindExactly       = "Exactly"
	KindJSONEq        = "JSONEq"
	KindYAMLEq        = "YAMLEq"
	KindElementsMatch = "ElementsMatch"
	KindNotEqual      = "NotEqual"
	KindLen           = "Len"
	KindContains      = "Contains"
	KindNotContains   = "NotContains"
	KindSubset        = "Subset"
	KindNotNil        = "NotNil"
	KindNotEmpty      = "NotEmpty"
	KindNotZero       = "NotZero"
	KindTrue          = "True"
	KindNil           = "Nil"
	KindEmpty         = "Empty"
	KindZero          = "Zero"
	KindFalse         = "False"

	KindErrorIs       = "ErrorIs"
	KindNotErrorIs    = "NotErrorIs"
	KindErrorAs       = "ErrorAs"
	KindErrorContains = "ErrorContains"
	KindEqualError    = "EqualError"
	KindError         = "Error"
	KindNoError       = "NoError"

	// KindTFail is a t.Error, t.Errorf, t.Fatal or t.Fatalf call.
	KindTFail = "t.Fail"

	// KindExpect is one mock expectation set up with EXPECT() or On.
	KindExpect = "EXPECT"
	// KindExpectValue is an argument of an expectation that matches a value.
	KindExpectValue = "EXPECT.value"
	// KindExpectAny is an argument of an expectation that matches anything.
	KindExpectAny = "EXPECT.any"
	// KindTimes is a call count set with Times, Once or Twice.
	KindTimes = "Times"
	// KindMaybe is an expectation made optional with Maybe.
	KindMaybe = "Maybe"
	// KindNewMock is a mock built by a constructor that receives t and asserts its expectations at cleanup.
	KindNewMock = "NewMock"
	// KindBareMock is a mock built without its constructor, which skips the cleanup assertions.
	KindBareMock = "BareMock"
)
