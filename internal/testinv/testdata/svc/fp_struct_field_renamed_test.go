package a_test

import "testing"

func Test_FpStructFieldRenamed(t *testing.T) {
	t.Log(struct{ title string }{title: "a"})
}
