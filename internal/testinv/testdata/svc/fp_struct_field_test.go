package a_test

import "testing"

func Test_FpStructField(t *testing.T) {
	t.Log(struct{ name string }{name: "a"})
}
