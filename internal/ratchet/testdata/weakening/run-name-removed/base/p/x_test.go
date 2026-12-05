package p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRuns(t *testing.T) {
	check := func(t *testing.T) {
		assert.True(t, ok())
	}

	t.Run("a", check)
	t.Run("b", check)
}
