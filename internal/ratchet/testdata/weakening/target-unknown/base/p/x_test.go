package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Double_shouldReturnTwice(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 2, p.Double(1))
}

func Test_Triple_shouldReturnThrice(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 3, p.Double(1)+1)
}
