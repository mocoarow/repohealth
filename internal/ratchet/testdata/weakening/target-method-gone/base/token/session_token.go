package token

import "time"

type SessionToken struct {
	revoked   bool
	createdAt time.Time
	expiresAt time.Time
}

func (t *SessionToken) IsRevoked() bool { return t.revoked }

func (t *SessionToken) IsExpired(now time.Time) bool { return now.After(t.expiresAt) }

func (t *SessionToken) IsAbsoluteExpired(now time.Time, maxTTL time.Duration) bool {
	return now.After(t.createdAt.Add(maxTTL))
}

func (t *SessionToken) IsValid(now time.Time, maxTTL time.Duration) bool {
	return !t.IsRevoked() && !t.IsExpired(now) && !t.IsAbsoluteExpired(now, maxTTL)
}
