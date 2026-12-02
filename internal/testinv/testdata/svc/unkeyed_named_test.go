package a_test

import "testing"

type testCase struct {
	name string
	want int
}

func Test_UnkeyedNamed(t *testing.T) {
	tests := []testCase{
		{"a", 2},
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
