package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ExpectedLen(t *testing.T) {
	assert.Len(t, got, 3)
}
