package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_FpLiteral(t *testing.T) {
	want := 2
	got, err := run(want)
	assert.Equal(t, want, got)
	assert.ErrorIs(t, err, domain.ErrA)
}
