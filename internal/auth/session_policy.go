package auth

import (
	"fmt"
	"time"
)

func sessionExpiration(now time.Time, ttl time.Duration) (time.Time, error) {
	if now.IsZero() {
		return time.Time{}, fmt.Errorf("session start time is required")
	}
	if ttl <= 0 {
		return time.Time{}, fmt.Errorf("session ttl must be positive")
	}
	return now.Add(ttl), nil
}
