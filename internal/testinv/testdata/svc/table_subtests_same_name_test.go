package a_test

import "testing"

func Test_SameName(t *testing.T) {
	t.Run("one", func(t *testing.T) {
		tests := []struct{ name string }{
			{name: "a"},
			{name: "b"},
			{name: "c"},
		}
		for _, tt := range tests {
			t.Log(tt.name)
		}
	})
	t.Run("two", func(t *testing.T) {
		tests := []struct{ name string }{
			{name: "d"},
			{name: "e"},
		}
		for _, tt := range tests {
			t.Log(tt.name)
		}
	})
}
