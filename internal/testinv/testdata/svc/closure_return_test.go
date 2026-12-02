package a_test

import "testing"

func Test_ClosureReturn(t *testing.T) {
	build := func() []struct{ want int } {
		return []struct{ want int }{{want: 1}}
	}
	t.Log(build())
}
