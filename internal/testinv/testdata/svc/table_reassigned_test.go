package a_test

import "testing"

func Test_Reassigned(t *testing.T) {
	tests := []struct{ name string }{
		{name: "a"},
		{name: "b"},
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
	tests = []struct{ name string }{
		{name: "c"},
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
