package a_test

import "testing"

func Test_BareMockUnexported(t *testing.T) {
	m := &mockRepo{}
	_ = m
}
