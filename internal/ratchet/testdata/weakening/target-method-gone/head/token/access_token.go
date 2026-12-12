package token

import "time"

type AccessToken struct {
	revoked   bool
	expiresAt time.Time
}

func (t *AccessToken) IsRevoked() bool { return t.revoked }

func (t *AccessToken) IsExpired(now time.Time) bool { return now.After(t.expiresAt) }
