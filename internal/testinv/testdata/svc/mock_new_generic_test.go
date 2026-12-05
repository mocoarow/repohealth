package a_test

import "testing"

func Test_NewMockGeneric(t *testing.T) {
	m := NewMockRepo[int](t)
	_ = m
}
