package a_test

import (
	"testing"

	a "github.com/stretchr/testify/assert"
	r "github.com/stretchr/testify/require"
)

func Test_Alias(t *testing.T) {
	a.Equal(t, 1, 1)
	r.NoError(t, nil)
}
