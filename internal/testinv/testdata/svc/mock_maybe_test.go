package a_test

import "testing"

func Test_Maybe(t *testing.T) {
	m := build(t)
	m.EXPECT().Find().Return(1).Maybe()
}
