package ddex_sftp

import (
	"io"
	"os"

	"github.com/yongjohnlee80/ddex-sftp/auth"
)

// FileInfo represents a file metadata interface that extends os.FileInfo with
// additional owner and group information.
type FileInfo interface {
	os.FileInfo

	// Owner returns the name of the user who owns the file.
	Owner() string

	// Group returns the group ownership of the file as a string.
	Group() string
}

// Driver represents an interface for interacting with a storage system and
// performing file and directory operations.
type Driver interface {
	// Stat retrieves the metadata of the object or directory at the specified
	// path within the storage and returns it.
	Stat(*Context, string) (os.FileInfo, error)

	// ListDir traverses the specified directory and applies the callback
	// function to each encountered file or directory.
	ListDir(*Context, string, func(os.FileInfo) error) error

	// DeleteDir removes a directory and all its contents recursively from the
	// storage associated with the driver.
	DeleteDir(*Context, string) error

	// DeleteFile deletes the specified file identified by its path.
	// Returns an error if the operation fails.
	DeleteFile(*Context, string) error

	// Rename changes the name of a resource identified by the given old name to
	// the specified new name within the provided context.
	Rename(*Context, string, string) error

	// MakeDir creates a new directory at the specified path within the storage
	// system. Returns an error if creation fails.
	MakeDir(*Context, string) error

	// GetFile retrieves a file starting from the specified offset in bytes and
	// returns the remaining size, reader, and any error.
	GetFile(*Context, string, int64) (int64, io.ReadCloser, error)

	// PutFile uploads data to the specified destination path.
	// Returns the number of bytes written and an error if the operation fails.
	PutFile(*Context, string, io.Reader) (int64, error)
}

// DriverFactory is a function type that creates and returns a Driver instance
// for a given User or an error if creation fails.
type DriverFactory func(u auth.User) (Driver, error)
