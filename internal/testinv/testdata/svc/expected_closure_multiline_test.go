package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ExpectedClosureMultiLine(t *testing.T) {
	assert.Equal(t, func() int {
		x := 1
		return x
	}(), got)
}
