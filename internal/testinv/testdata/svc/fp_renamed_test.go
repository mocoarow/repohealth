package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_FpRenamed(tb *testing.T) {

	expected := 1
	actual, e := run(expected)
	assert.Equal(tb, expected, actual)
	assert.ErrorIs(tb, e, domain.ErrA)
}
