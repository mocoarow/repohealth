package a_test

import "testing"

func Test_NewMock(t *testing.T) {
	m := mocks.NewMockRepo(t)
	_ = m
}
