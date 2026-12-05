package a_test

import "testing"

func Test_FpClosure(t *testing.T) {
	for _, tt := range []int{1} {
		func(x int) { t.Log(tt, x) }(tt)
	}
}
