package a_test

import "testing"

func Test_TParam(t *testing.T) {
	t.Error("a")
	t.Errorf("b")
	t.Fatal("c")
	t.Fatalf("d")
}
