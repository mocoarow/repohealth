package a_test

import "testing"

func Test_FpOneLine(t *testing.T) {
	double := func(x int) int { return x * 2 }
	t.Log(double(1))
}
