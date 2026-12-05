package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ExpectedLocal(t *testing.T) {
	want := 1
	assert.Equalf(t, want, got, "msg")
}
