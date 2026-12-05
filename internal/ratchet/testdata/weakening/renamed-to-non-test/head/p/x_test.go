package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func testA(t *testing.T) {
	assert.Equal(t, 1, one())
}
