package a_test

import "testing"

func Test_BareMockGeneric(t *testing.T) {
	m := &MockRepo[int]{}
	_ = m
}
