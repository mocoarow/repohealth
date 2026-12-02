package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ExpectedMultiLine(t *testing.T) {
	assert.Equal(t, []int{
		1,
		2,
	}, got)
}
