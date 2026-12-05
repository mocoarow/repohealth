package a_test

import "testing"

func Test_TableTwice(t *testing.T) {
	tests := []struct{ name string }{
		{name: "a"},
		{name: "b"},
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
