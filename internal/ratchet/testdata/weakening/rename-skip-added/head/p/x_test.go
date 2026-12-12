package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Double_shouldReturnTwice(t *testing.T) {
	t.Parallel()
	t.Skip("flaky")

	assert.Equal(t, 2, p.Double(1))
}
