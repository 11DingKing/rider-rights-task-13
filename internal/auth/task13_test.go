package auth

import (
	"testing"
	"time"
)

func TestSessionExpirationRejectsNonPositiveTTL(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	for _, ttl := range []time.Duration{0, -time.Minute} {
		if _, err := sessionExpiration(now, ttl); err == nil {
			t.Fatalf("ttl %s was accepted", ttl)
		}
	}
}
