package a_test

import "testing"

func Test_ExpectTimes(t *testing.T) {
	m := build(t)
	m.EXPECT().Times(3)
}
