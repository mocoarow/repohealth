package token_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"example.com/token"
)

func Test_RefreshToken_IsRevoked_shouldReturnFalse_whenNotRevoked(t *testing.T) {
	t.Parallel()

	tk := token.RefreshToken{}

	assert.False(t, tk.IsRevoked())
}

func Test_RefreshToken_IsExpired_shouldReturnTrue_whenNowIsAfterExpiresAt(t *testing.T) {
	t.Parallel()

	tk := token.RefreshToken{}

	assert.True(t, tk.IsExpired(time.Unix(2, 0)))
}

func Test_RefreshToken_IsExpired_shouldReturnFalse_whenNowIsBeforeExpiresAt(t *testing.T) {
	t.Parallel()

	tk := token.RefreshToken{}

	assert.False(t, tk.IsExpired(time.Unix(0, 0)))
}
