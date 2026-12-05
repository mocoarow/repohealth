package a_test

import "testing"

func Test_Map(t *testing.T) {
	tests := map[string]struct{ n int }{
		"a": {n: 1},
		"b": {n: 2},
		"c": {n: 3},
		"d": {n: 4},
	}
	for name, tt := range tests {
		t.Log(name, tt.n)
	}
}
