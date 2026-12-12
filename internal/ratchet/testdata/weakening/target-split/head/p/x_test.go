package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Double_shouldReturnTwice(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 4, p.Double(2))
}

func Test_Double_shouldReturnTwice_whenInputIsNegative(t *testing.T) {
	t.Parallel()

	assert.Equal(t, -2, p.Double(-1))
}
