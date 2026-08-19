package auth

import "time"

func sessionExpiration(now time.Time, ttl time.Duration) (time.Time, error) {
	return now.Add(ttl), nil
}
