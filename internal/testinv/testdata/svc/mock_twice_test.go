package a_test

import "testing"

func Test_Twice(t *testing.T) {
	m := build(t)
	m.EXPECT().Find().Return(1).Twice()
}
