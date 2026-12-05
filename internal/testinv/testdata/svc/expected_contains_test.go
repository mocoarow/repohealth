package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ExpectedContains(t *testing.T) {
	assert.Contains(t, got, "x")
}
