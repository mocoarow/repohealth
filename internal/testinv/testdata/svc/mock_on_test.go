package a_test

import "testing"

func Test_On(t *testing.T) {
	m := build(t)
	m.On("Find", 1, "x").Return(2)
}
