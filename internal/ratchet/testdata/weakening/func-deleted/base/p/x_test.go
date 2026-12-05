package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKeep(t *testing.T) {
	assert.Equal(t, 1, one())
}

func TestGone(t *testing.T) {
	assert.Equal(t, 2, two())
}
