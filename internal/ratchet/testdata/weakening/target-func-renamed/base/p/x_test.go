package p_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"example.com/p"
)

func Test_Foo_shouldReturnOne(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 1, p.Foo())
}
