package ddex_sftp

import (
	"io"
)

// reader is a structure that combines an io.Reader with a DataLimiter to
// enforce rate-limiting during read operations.
type reader struct {
	r io.Reader
	l RateLimiter
}

// Read reads data into the provided byte slice and waits for the specified
// amount of data to be processed.
func (r *reader) Read(buf []byte) (int, error) {
	n, err := r.r.Read(buf)
	r.l.Wait(int64(n))
	return n, err
}

// LimitReader returns a reader with limiter
func LimitReader(r io.Reader, l RateLimiter) io.Reader {
	return &reader{
		r: r,
		l: l,
	}
}
