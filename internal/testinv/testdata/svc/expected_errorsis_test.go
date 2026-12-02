package a_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ExpectedErrorIs(t *testing.T) {
	require.ErrorIs(t, err, domain.ErrNotFound)
}
