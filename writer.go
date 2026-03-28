package ddex_sftp

import (
	"io"
)

// writer is a struct that wraps an io.Writer and enforces rate limiting using
// a DataLimiter.
type writer struct {
	w io.Writer
	l RateLimiter
}

// Write writes data from the provided byte slice to the underlying writer while
// enforcing rate limiting via DataLimiter.
func (w *writer) Write(buf []byte) (int, error) {
	w.l.Wait(int64(len(buf)))
	return w.w.Write(buf)
}

// LimitWriter returns a writer with limiter
func LimitWriter(w io.Writer, l RateLimiter) io.Writer {
	return &writer{
		w: w,
		l: l,
	}
}
