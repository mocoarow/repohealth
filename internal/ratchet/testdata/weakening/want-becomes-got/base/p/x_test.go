package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	got := one()
	want := 1
	assert.Equal(t, want, got)
}
