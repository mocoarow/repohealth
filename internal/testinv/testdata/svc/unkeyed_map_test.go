package a_test

import "testing"

type testCase struct {
	name string
	want int
}

func Test_UnkeyedMap(t *testing.T) {
	tests := map[string]testCase{
		"x": {"a", 3},
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
