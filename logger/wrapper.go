package logger

import (
	"fmt"
)

// Wrapper is a generic type that combines a Logger implementation and
// an arbitrary context for additional state or data.
type Wrapper[T any] struct {
	Logger[T]

	// Context holds additional state or data associated with the Wrapper instance.
	Context any
}

// NewWrapper initializes and returns a new Wrapper instance with the given
// logger and optional contextual data.
func NewWrapper[T Severity](logger Logger[T], ctx any) Wrapper[T] {
	return Wrapper[T]{Logger: logger, Context: ctx}
}

// Log sends a log message with the specified severity and payload using the
// underlying Logger implementation.
func (w Wrapper[T]) Log(severity T, payload interface{}) {
	w.Logger.Log(severity, fmt.Sprintf("{%+v} %+v", w.Context, payload))
}
