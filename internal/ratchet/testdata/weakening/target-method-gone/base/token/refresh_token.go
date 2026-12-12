package token

import "time"

type RefreshToken struct {
	revoked   bool
	expiresAt time.Time
}

func (t *RefreshToken) IsRevoked() bool { return t.revoked }

func (t *RefreshToken) IsExpired(now time.Time) bool { return now.After(t.expiresAt) }

func (t *RefreshToken) IsValid(now time.Time) bool { return !t.IsRevoked() && !t.IsExpired(now) }
