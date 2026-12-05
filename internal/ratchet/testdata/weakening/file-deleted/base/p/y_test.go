package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGone(t *testing.T) {
	assert.Equal(t, 2, two())
}
