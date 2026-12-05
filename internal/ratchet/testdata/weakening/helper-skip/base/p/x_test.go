package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	check(t)
}

func check(t *testing.T) {
	assert.Equal(t, 1, one())
}
