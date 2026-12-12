package token_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"example.com/token"
)

func Test_SessionToken_IsValid_shouldReturnTrue_whenAllChecksPass(t *testing.T) {
	t.Parallel()

	tk := token.SessionToken{}

	assert.True(t, tk.IsValid(time.Unix(0, 0), time.Hour))
}

func Test_SessionToken_IsValid_shouldReturnFalse_whenRevoked(t *testing.T) {
	t.Parallel()

	tk := token.SessionToken{}

	assert.False(t, tk.IsValid(time.Unix(2, 0), time.Hour))
}

func Test_SessionToken_IsValid_shouldReturnFalse_whenExpired(t *testing.T) {
	t.Parallel()

	tk := token.SessionToken{}

	assert.False(t, tk.IsValid(time.Unix(3, 0), time.Hour))
}

func Test_SessionToken_IsValid_shouldReturnFalse_whenAbsoluteExpired(t *testing.T) {
	t.Parallel()

	tk := token.SessionToken{}

	assert.False(t, tk.IsValid(time.Unix(4, 0), time.Second))
}
