package a_test

import "testing"

func Test_ObjScope(t *testing.T) {
	tests := []struct{ name string }{{name: "a"}, {name: "b"}}
	t.Run("inner", func(t *testing.T) {
		tests := []struct{ name string }{{name: "c"}}
		for _, tt := range tests {
			t.Log(tt.name)
		}
	})
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
