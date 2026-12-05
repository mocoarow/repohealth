package a_test

import "testing"

func Test_BareMockNew(t *testing.T) {
	m := new(MockRepo)
	_ = m
}
