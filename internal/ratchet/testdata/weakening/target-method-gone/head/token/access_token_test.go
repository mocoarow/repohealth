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

func Test_AccessToken_IsRevoked_shouldReturnFalse_whenNotRevoked(t *testing.T) {
	t.Parallel()

	tk := token.AccessToken{}

	assert.False(t, tk.IsRevoked())
}
