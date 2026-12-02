package a_test

import "testing"

func Test_Skips(t *testing.T) {
	t.Skip("a")
	t.Skipf("b")
	t.SkipNow()
}
