package a_test

import "testing"

func Test_Slice(t *testing.T) {
	for _, tt := range []struct{ name string }{
		{name: "a"},
		{name: "b"},
		{name: "c"},
	} {
		t.Log(tt.name)
	}
}
