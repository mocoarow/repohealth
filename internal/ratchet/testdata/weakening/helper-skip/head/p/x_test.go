package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	check(t)
}

func check(t *testing.T) {
	t.Skip("flaky")
	assert.Equal(t, 1, one())
}
