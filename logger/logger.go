package logger

import (
	"fmt"
)

const (
	ArgSessionID   = "SessionID"
	ArgUserName    = "User"
	ArgContextName = "Context"
)

// Logger is a generic interface for logging messages with a specified severity type and payload.
type Logger[SeverityType any] interface {
	Log(severity SeverityType, payload interface{})
}

// LogInfo logs a payload with the SeverityInfo level using the provided Logger instance.
func LogInfo(l Logger[Severity], payload interface{}) {
	l.Log(SeverityInfo, payload)
}

// LogNotice logs a message with the severity level `SeverityNotice` using the provided logger and payload.
func LogNotice(l Logger[Severity], payload interface{}) {
	l.Log(SeverityNotice, payload)
}

// LogDebug sends a log message with SeverityDebug using the provided Logger implementation.
func LogDebug(l Logger[Severity], payload interface{}) {
	l.Log(SeverityDebug, payload)
}

// LogError logs the given payload as an error using the provided Logger implementation.
func LogError(l Logger[Severity], err error, payload interface{}) {
	l.Log(SeverityError, fmt.Errorf("%w: %+v", err, payload).Error())
}

// LogWarning logs a message with a warning severity using the provided logger instance.
func LogWarning(l Logger[Severity], err error, payload interface{}) {
	l.Log(SeverityWarning, fmt.Errorf("%w: %+v", err, payload).Error())
}

// LogCritical logs a critical severity message using the provided logger and payload.
func LogCritical(l Logger[Severity], err error, payload interface{}) {
	l.Log(SeverityCritical, fmt.Errorf("%w: %+v", err, payload).Error())
}
