package ddex_sftp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/yongjohnlee80/ddex-sftp/auth"
	errs "github.com/yongjohnlee80/ddex-sftp/error"
)

// LocalDriverFactory creates a DriverFactory configured to produce LocalDriver
// instances with a user-specific root path for sandboxed environments.
func LocalDriverFactory(rootPath string) DriverFactory {
	return func(u auth.User) (Driver, error) {
		userPath := strings.TrimPrefix(u.GetRootPath(), string(os.PathSeparator))
		return NewLocalDriver(rootPath + string(os.PathSeparator) + userPath)
	}
}

// LocalDriver represents a driver implementation for local file system
// operations, rooted at the specified directory.
type LocalDriver struct {
	RootPath string
}

// NewLocalDriver creates a new instance of LocalDriver with the specified
// rootPath after verifying its absolute path.
func NewLocalDriver(rootPath string) (Driver, error) {
	rp, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}
	return &LocalDriver{
		RootPath: rp,
	}, nil
}

// realPath resolves a given relative path to an absolute path within the root
// directory of the LocalDriver instance.
func (d *LocalDriver) realPath(path string) string {
	paths := strings.Split(path, string(os.PathSeparator))
	return filepath.Join(append([]string{d.RootPath}, paths...)...)
}

// Stat retrieves the file information for a specified path within the root
// directory of the LocalDriver instance.
func (d *LocalDriver) Stat(c *Context, path string) (os.FileInfo, error) {
	basepath := d.realPath(path)
	rPath, err := filepath.Abs(basepath)
	if err != nil {
		return nil, err
	}
	return os.Lstat(rPath)
}

// ListDir traverses the specified directory and invokes the callback function
// for each file or directory encountered.
func (d *LocalDriver) ListDir(
	c *Context,
	path string,
	callback func(os.FileInfo) error) error {
	basepath := d.realPath(path)
	return filepath.Walk(basepath, func(f string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rPath, _ := filepath.Rel(basepath, f)
		if rPath == info.Name() {
			err = callback(info)
			if err != nil {
				return err
			}
			if info.IsDir() {
				return filepath.SkipDir
			}
		}
		return nil
	})
}

// DeleteDir deletes the specified directory and all its contents.
// Returns an error if the path is not a directory.
func (d *LocalDriver) DeleteDir(c *Context, path string) error {
	rPath := d.realPath(path)
	f, err := os.Lstat(rPath)
	if err != nil {
		return err
	}
	if f.IsDir() {
		return os.RemoveAll(rPath)
	}
	return errs.NotDirectory
}

// DeleteFile removes the file at the specified path.
// Returns an error if the path does not exist or is a directory.
func (d *LocalDriver) DeleteFile(c *Context, path string) error {
	rPath := d.realPath(path)
	f, err := os.Lstat(rPath)
	if err != nil {
		return err
	}
	if !f.IsDir() {
		return os.Remove(rPath)
	}
	return errs.NotFile
}

// Rename renames a file or directory from the specified source path to the
// target path within the LocalDriver root directory.
func (d *LocalDriver) Rename(c *Context, from string, to string) error {
	oldPath := d.realPath(from)
	newPath := d.realPath(to)
	return os.Rename(oldPath, newPath)
}

// MakeDir creates a directory and any necessary parent directories at the
// specified path relative to the root directory.
func (d *LocalDriver) MakeDir(c *Context, path string) error {
	rPath := d.realPath(path)
	return os.MkdirAll(rPath, os.ModePerm)
}

// GetFile retrieves a file at the specified path starting from the provided
// offset, returning its size, a ReadCloser, and an error.
func (d *LocalDriver) GetFile(
	c *Context,
	path string,
	offset int64,
) (int64, io.ReadCloser, error) {
	rPath := d.realPath(path)
	f, err := os.Open(rPath)
	if err != nil {
		return 0, nil, err
	}
	defer func() {
		if err != nil && f != nil {
			f.Close()
		}
	}()

	info, err := f.Stat()
	if err != nil {
		return 0, nil, err
	}

	_, err = f.Seek(offset, io.SeekStart)
	if err != nil {
		return 0, nil, err
	}

	return info.Size() - offset, f, nil
}

// PutFile writes data from the provided reader to a file at the given
// destination path.
// Returns the number of bytes written and an error, if any.
func (d *LocalDriver) PutFile(
	c *Context,
	dest string,
	data io.Reader,
) (int64, error) {
	rPath := d.realPath(dest)
	f, err := os.Create(rPath)
	if err != nil {
		return 0, fmt.Errorf("put file error: %w", err)
	}
	defer f.Close()
	bytes, err := io.Copy(f, data)
	if err != nil {
		return 0, fmt.Errorf("put file error: %w", err)
	}
	return bytes, nil
}
