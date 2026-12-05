package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_FpBase(t *testing.T) {
	// first comment
	want := 1
	got, err := run(want)
	assert.Equal(t, want, got)
	assert.ErrorIs(t, err, domain.ErrA)
}
