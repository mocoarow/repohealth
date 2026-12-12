package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Counter_Value_shouldReturnZero_whenNew(t *testing.T) {
	t.Parallel()

	var c p.Counter

	assert.Equal(t, 0, c.Value())
}
