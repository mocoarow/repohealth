package a_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_FpAssertion(t *testing.T) {
	want := 1
	got, err := run(want)
	assert.NotNil(t, want, got)
	assert.ErrorIs(t, err, domain.ErrA)
}
