package error

import (
	"errors"
)

var (
	// InvalidCredentials indicates an authentication error due to invalid or
	// incorrect user credentials.
	InvalidCredentials = errors.New("invalid credentials")

	// InvalidOperation represents an error for an invalid or unsupported
	// operation.
	InvalidOperation = errors.New("invalid operation")

	// IPNotAllowed indicates that the provided IP address is not permitted
	// to perform the requested operation.
	IPNotAllowed = errors.New("IP address not allowed")

	// NotDirectory represents an error indicating that the specified path is
	// not a directory.
	NotDirectory = errors.New("not a directory")

	// NotFile is an error returned when an operation expects a file
	// but encounters a non-file entity instead.
	NotFile = errors.New("not a file")

	// OffsetOutOfRange indicates that the specified offset is outside the
	// valid range for the operation.
	OffsetOutOfRange = errors.New("offset out of range")

	// OpUnsupported is an error returned when an operation is not supported.
	OpUnsupported = errors.New("operation unsupported")
)
