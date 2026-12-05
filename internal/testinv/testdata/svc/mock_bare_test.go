package a_test

import "testing"

func Test_BareMock(t *testing.T) {
	m := &MockRepo{}
	_ = m
}
