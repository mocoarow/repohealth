package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	var target *BoomError
	assert.ErrorAs(t, run(), &target)
	assert.NoError(t, prepare())
}
