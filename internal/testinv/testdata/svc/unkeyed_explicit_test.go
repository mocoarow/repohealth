package a_test

import "testing"

type testCase struct {
	name string
	want int
}

func Test_UnkeyedExplicit(t *testing.T) {
	tests := []any{
		testCase{"a", 4},
	}
	for _, tt := range tests {
		t.Log(tt)
	}
}
