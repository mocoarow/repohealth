package p

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestA(t *testing.T) {
	require.Equal(t, 1, one())
}
