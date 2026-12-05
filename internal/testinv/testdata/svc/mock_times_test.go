package a_test

import "testing"

func Test_Times(t *testing.T) {
	m := build(t)
	m.EXPECT().Find().Return(1).Once()
	m.EXPECT().Find().Return(1).Times(2)
}
