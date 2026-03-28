package ddex_sftp

import (
	"time"
)

// RateLimiter defines an interface for controlling the rate of some actions
// over time.
type RateLimiter interface {
	Wait(count int64)
}

// DataLimiter is a struct used to enforce rate limiting by tracking the rate,
// count, and time of operations.
type DataLimiter struct {
	rate  time.Duration
	count int64
	t     time.Time
}

// NewLimiter creates and returns a new RateLimiter instance configured with
// the specified rate.
func NewLimiter(rate int64) RateLimiter {
	return &DataLimiter{
		rate:  time.Duration(rate),
		count: 0,
		t:     time.Now(),
	}
}

// Wait enforces rate limiting by pausing execution if the permitted rate is
// exceeded based on the given count.
func (l *DataLimiter) Wait(count int64) {
	if l.rate == 0 {
		return
	}
	l.count += count
	t := time.Duration(l.count)*time.Second/l.rate - time.Since(l.t)
	if t > 0 {
		time.Sleep(t)
	}
}
