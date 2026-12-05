package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	got := one()
	assert.Equal(t, got, got)
}
