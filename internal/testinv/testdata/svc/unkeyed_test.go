package a_test

import "testing"

func Test_Unkeyed(t *testing.T) {
	tests := []struct {
		name, label string
		want        int
	}{
		{"a", "l", 1},
	}
	for _, tt := range tests {
		t.Log(tt.name)
	}
}
