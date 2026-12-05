package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ExpectedComment(t *testing.T) {
	assert.Equal(t, []int{1 /* one */, 2}, got)
}
