package a_test

import "testing"

func Test_FpConstLabelRenamed(t *testing.T) {
	const max = 3
	type item struct{ n int }
Loop:
	for j := 0; j < max; j++ {
		t.Log(item{n: j})
		break Loop
	}
}
