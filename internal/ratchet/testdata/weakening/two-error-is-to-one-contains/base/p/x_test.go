package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	assert.ErrorIs(t, run(), errBoom)
	assert.ErrorIs(t, stop(), errBoom)
}
