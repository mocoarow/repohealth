package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	assert.NoError(t, run())
	assert.Equal(t, 1, one())
}
