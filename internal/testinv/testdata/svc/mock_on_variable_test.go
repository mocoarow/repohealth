package a_test

import "testing"

func Test_OnVariable(t *testing.T) {
	m := build(t)
	m.On(name, 1)
}
