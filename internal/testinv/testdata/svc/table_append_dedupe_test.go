package a_test

import "testing"

type testCase struct {
	name string
	want int
}

func Test_AppendDedupe(t *testing.T) {
	tests := []testCase{{"a", 1}, {"b", 2}}
	for range tests {
		t.Log("first")
	}
	tests = append(tests, testCase{"c", 3})
	for range tests {
		t.Log("second")
	}
}
