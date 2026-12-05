package a_test

import "testing"

type testCase struct {
	name string
	want int
}

var tests = append(tests, testCase{"x", 1})

func Test_SelfRef(t *testing.T) {
	for range tests {
		t.Log("loop")
	}
}
