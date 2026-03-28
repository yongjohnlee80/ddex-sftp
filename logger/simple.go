package logger

import (
	"log"
)

// SimpleLogger is a basic CLI application logger, which satisfies
// logger.SimpleLogger interface
type SimpleLogger struct {
	Context any
}

// NewLogger creates a new CLI SimpleLogger instance with the provided context.
func NewLogger(ctx any) Logger[Severity] {
	return &SimpleLogger{Context: ctx}
}

// Log logs a message with the specified severity and contextual information.
func (l SimpleLogger) Log(severity Severity, payload interface{}) {
	log.Printf("[%s] {%+v} %+v", severity, l.Context, payload)
}
