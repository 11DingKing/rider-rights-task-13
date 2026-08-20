package auth

import "time"

func sessionExpiration(now time.Time, ttl time.Duration) (time.Time, error) {
	if ttl <= 0 {
		return time.Time{}, ErrInvalidSessionTTL
	}
	return now.Add(ttl), nil
}
