package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Mixed(t *testing.T) {
	assert.Equal(t, 1, 1)
	require.Equal(t, 1, 1)
	require.ErrorIs(t, nil, nil)
}
