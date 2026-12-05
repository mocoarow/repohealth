package a_test

import "testing"

func Test_FpClosureRenamed(t *testing.T) {
	for _, item := range []int{1} {
		func(y int) { t.Log(item, y) }(item)
	}
}
