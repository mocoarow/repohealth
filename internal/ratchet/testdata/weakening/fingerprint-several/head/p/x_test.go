package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestB(t *testing.T) {
	assert.Equal(t, 1, one())
}

func TestC(t *testing.T) {
	assert.Equal(t, 1, one())
}
