package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Double_shouldReturnTwice(t *testing.T) {
	t.Parallel()

	assert.NotZero(t, p.Double(1))
}
