package a_test

import "testing"

func Test_FpConstLabel(t *testing.T) {
	const limit = 3
	type row struct{ n int }
Outer:
	for i := 0; i < limit; i++ {
		t.Log(row{n: i})
		break Outer
	}
}
