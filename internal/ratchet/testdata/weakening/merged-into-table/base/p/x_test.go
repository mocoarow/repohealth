package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOne(t *testing.T) {
	assert.Equal(t, 1, one())
}

func TestTwo(t *testing.T) {
	assert.Equal(t, 2, two())
}
