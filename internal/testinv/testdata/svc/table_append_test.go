package a_test

import "testing"

type testCase struct {
	name string
	want int
}

func helper() []testCase { return nil }

func Test_Append(t *testing.T) {
	tests := append(helper(), []testCase{{"a", 1}, {"b", 2}}...)
	tests = append(tests, testCase{"c", 3})
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
