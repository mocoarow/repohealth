package a_test

import "testing"

func Test_LocalVar(t *testing.T) {
	var tests = []struct{ name string }{{"a"}, {"b"}}
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
