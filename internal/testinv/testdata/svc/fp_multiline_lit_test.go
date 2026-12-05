package a_test

import "testing"

func Test_FpMultiLine(t *testing.T) {
	twice := func(n int) int {
		return n * 2
	}
	t.Log(twice(1))
}
