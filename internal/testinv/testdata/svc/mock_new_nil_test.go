package a_test

import "testing"

func Test_NewMockNil(t *testing.T) {
	m := mocks.NewMockRepo(nil)
	_ = m
}
