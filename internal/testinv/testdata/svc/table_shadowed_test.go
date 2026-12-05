package a_test

import "testing"

var tests = []struct{ name string }{
	{name: "a"},
	{name: "b"},
}

func load() []struct{ name string } { return nil }

func Test_Shadowed(t *testing.T) {
	tests := load()
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
