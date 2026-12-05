package a_test

import "testing"

func Test_NewMockUnexported(t *testing.T) {
	m := newMockRepo(t)
	_ = m
}
