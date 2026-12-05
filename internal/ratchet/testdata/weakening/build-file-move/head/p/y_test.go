//go:build manual

package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMoved(t *testing.T) {
	assert.Equal(t, 2, two())
}
