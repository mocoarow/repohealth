package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Double_shouldReturnTwice_whenOne(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 2, p.Double(1))
}

func Test_Double_shouldReturnTwice_whenTwo(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 4, p.Double(2))
}
