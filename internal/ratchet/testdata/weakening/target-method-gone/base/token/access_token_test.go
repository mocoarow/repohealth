package token_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"example.com/token"
)

func Test_AccessToken_IsExpired_shouldReturnTrue_whenNowIsAfterExpiresAt(t *testing.T) {
	t.Parallel()

	tk := token.AccessToken{}

	assert.True(t, tk.IsExpired(time.Unix(1, 0)))
}

func Test_AccessToken_IsValid_shouldReturnTrue_whenNotRevokedAndNotExpired(t *testing.T) {
	t.Parallel()

	tk := token.AccessToken{}

	assert.True(t, tk.IsValid(time.Unix(0, 0)))
}

func Test_AccessToken_IsValid_shouldReturnFalse_whenRevoked(t *testing.T) {
	t.Parallel()

	tk := token.AccessToken{}

	assert.False(t, tk.IsValid(time.Unix(2, 0)))
}

func Test_AccessToken_IsValid_shouldReturnFalse_whenExpired(t *testing.T) {
	t.Parallel()

	tk := token.AccessToken{}

	assert.False(t, tk.IsValid(time.Unix(3, 0)))
}
