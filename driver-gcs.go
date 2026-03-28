package ddex_sftp

import (
	"errors"
	"io"
	"os"
	"path"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"

	"github.com/yongjohnlee80/ddex-sftp/auth"
	errs "github.com/yongjohnlee80/ddex-sftp/error"
)

func GCSDriverFactory(client *storage.Client, bucket string) DriverFactory {
	return func(u auth.User) (Driver, error) {
		return NewGCSDriver(client, bucket, u.GetRootPath()), nil
	}
}

// GCSDriver implements the Driver interface for Google Cloud Storage.
// It provides methods for file and directory operations within a specific
// GCS bucket.
type GCSDriver struct {
	// client represents the Google Cloud Storage client used for operations
	// on GCS buckets and objects.
	client *storage.Client

	// bucket specifies the name of the Google Cloud Storage bucket used by the
	// GCSDriver for file operations.
	bucket string

	// rootDir specifies the root directory within the GCS bucket for sandboxed
	// file operations of a specific user.
	rootDir string
}

// NewGCSDriver initializes a new GCSDriver instance with the given storage
// client and bucket name.
func NewGCSDriver(client *storage.Client, bucket, rootDir string) Driver {
	return &GCSDriver{
		client:  client,
		bucket:  bucket,
		rootDir: rootDir,
	}
}

// gcsPath normalizes the given path by resolving it relative to the rootDir
// and removing any leading slashes.
func (d *GCSDriver) gcsPath(path string) string {
	p := d.rootDir + "/" + strings.TrimPrefix(path, "/")
	return strings.TrimPrefix(p, "/")
}

// gcsDirPath converts the given path to a normalized GCS directory path by
// ensuring it ends with a trailing slash.
func (d *GCSDriver) gcsDirPath(path string) string {
	p := d.gcsPath(path)
	if p != "" && !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return p
}

// Stat retrieves metadata for a file or directory at the given path in the GCS
// bucket. Returns os.FileInfo or an error.
func (d *GCSDriver) Stat(c *Context, p string) (os.FileInfo, error) {
	if p == "/" || p == "." || p == "" {
		return &gcsFileInfo{
			name:  "/",
			isDir: true,
		}, nil
	}

	gPath := d.gcsPath(p)
	obj := d.client.Bucket(d.bucket).Object(gPath)
	attrs, err := obj.Attrs(c)
	if err == nil {
		return &gcsFileInfo{
			name:    path.Base(attrs.Name),
			size:    attrs.Size,
			modTime: attrs.Updated,
			isDir:   strings.HasSuffix(attrs.Name, "/"),
		}, nil
	}

	// Check if it's a directory
	gDirPath := d.gcsDirPath(p)
	it := d.client.Bucket(d.bucket).Objects(c, &storage.Query{
		Prefix:    gDirPath,
		Delimiter: "/",
	})
	_, err = it.Next()
	if err == nil || errors.Is(err, iterator.Done) {
		if err == nil {
			return &gcsFileInfo{
				name:  path.Base(gDirPath),
				isDir: true,
			}, nil
		}
	}

	return nil, os.ErrNotExist
}

// ListDir retrieves and processes the contents of a given directory in GCS
// using a callback function.
func (d *GCSDriver) ListDir(
	c *Context,
	p string,
	callback func(os.FileInfo) error,
) error {
	gDirPath := d.gcsDirPath(p)
	it := d.client.Bucket(d.bucket).Objects(c, &storage.Query{
		Prefix:    gDirPath,
		Delimiter: "/",
	})

	for {
		attrs, err := it.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return err
		}

		var info gcsFileInfo
		if attrs.Prefix != "" {
			// It's a directory (common prefix)
			info = gcsFileInfo{
				name:  path.Base(attrs.Prefix),
				isDir: true,
			}
		} else {
			// It's an object
			if attrs.Name == gDirPath {
				continue // skip the directory itself
			}
			info = gcsFileInfo{
				name:    path.Base(attrs.Name),
				size:    attrs.Size,
				modTime: attrs.Updated,
				isDir:   strings.HasSuffix(attrs.Name, "/"),
			}
		}

		if err := callback(&info); err != nil {
			return err
		}
	}

	return nil
}

// DeleteDir removes all objects within the specified directory path in the
// GCS bucket, including the directory itself.
func (d *GCSDriver) DeleteDir(c *Context, p string) error {
	gDirPath := d.gcsDirPath(p)
	it := d.client.Bucket(d.bucket).Objects(c, &storage.Query{
		Prefix: gDirPath,
	})

	for {
		attrs, err := it.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return err
		}
		if err := d.client.Bucket(d.bucket).Object(attrs.Name).Delete(c); err != nil {
			return err
		}
	}
	return nil
}

// DeleteFile deletes the file located at the specified path within the GCS
// bucket. Returns an error if the operation fails.
func (d *GCSDriver) DeleteFile(c *Context, p string) error {
	return d.client.Bucket(d.bucket).Object(d.gcsPath(p)).Delete(c)
}

// Rename moves an object from the `from` path to the `to` path within the
// GCS bucket and deletes the source on success.
// GCS does not support moving directories, so we need to copy and delete them
// as follows:
// 1. List objects with the source prefix.
// 2. Calculate the new path for each object.
// 3. Copy and then Delete the original objects.
func (d *GCSDriver) Rename(c *Context, from, to string) error {
	srcPrefix := d.gcsPath(from)
	dstPrefix := d.gcsPath(to)

	// 1. List objects with the source prefix.
	iter := d.client.Bucket(d.bucket).Objects(c, &storage.Query{Prefix: srcPrefix})

	found := false
	for {
		attrs, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return err
		}
		found = true

		// 2. Calculate the new path for each object.
		relPath := strings.TrimPrefix(attrs.Name, srcPrefix)
		newPath := dstPrefix + relPath

		src := d.client.Bucket(d.bucket).Object(attrs.Name)
		dst := d.client.Bucket(d.bucket).Object(newPath)

		// 3. Copy and then Delete the original objects.
		if _, err := dst.CopierFrom(src).Run(c); err != nil {
			return err
		}
		if err := src.Delete(c); err != nil {
			return err
		}
	}

	if !found {
		return os.ErrNotExist
	}

	return nil
}

// MakeDir creates a directory at the specified path within the GCS bucket by
// writing a zero-byte object with a trailing slash.
func (d *GCSDriver) MakeDir(c *Context, p string) error {
	gDirPath := d.gcsDirPath(p)
	obj := d.client.Bucket(d.bucket).Object(gDirPath)
	w := obj.NewWriter(c)
	if err := w.Close(); err != nil {
		return err
	}
	return nil
}

// GetFile retrieves a file from the specified path in the GCS bucket with an
// optional byte offset to start reading from.
func (d *GCSDriver) GetFile(
	c *Context,
	p string,
	offset int64,
) (int64, io.ReadCloser, error) {
	gPath := d.gcsPath(p)
	obj := d.client.Bucket(d.bucket).Object(gPath)
	attrs, err := obj.Attrs(c)
	if err != nil {
		return 0, nil, err
	}

	if offset < 0 {
		offset = 0
	}

	if offset >= attrs.Size && attrs.Size > 0 {
		return 0, nil, errs.OffsetOutOfRange
	}

	r, err := obj.NewRangeReader(c, offset, -1)
	if err != nil {
		return 0, nil, err
	}

	return attrs.Size - offset, r, nil
}

// PutFile writes data from the provided reader to the specified destination
// path in the GCS bucket.
// Returns the number of bytes written or an error if the operation fails.
func (d *GCSDriver) PutFile(
	c *Context,
	dest string,
	data io.Reader,
) (int64, error) {
	gPath := d.gcsPath(dest)
	bucket := d.client.Bucket(d.bucket)
	obj := bucket.Object(gPath)

	w := obj.NewWriter(c)
	n, err := io.Copy(w, data)
	if err != nil {
		w.Close()
		return 0, err
	}
	if err := w.Close(); err != nil {
		return 0, err
	}
	return n, nil
}

// gcsFileInfo represents file or directory information in Google Cloud Storage.
// It includes attributes such as name, size, modification time, and type
// (file or directory).
type gcsFileInfo struct {
	name    string
	size    int64
	modTime time.Time
	isDir   bool
}

// Name returns the name of the file represented by the gcsFileInfo.
func (f *gcsFileInfo) Name() string {
	return f.name
}

// Size returns the size of the file in bytes.
func (f *gcsFileInfo) Size() int64 {
	return f.size
}

// Mode returns the os.FileMode for the gcsFileInfo. It reflects whether the
// file is a directory or a regular file.
func (f *gcsFileInfo) Mode() os.FileMode {
	if f.isDir {
		return os.ModeDir | 0755
	}
	return 0644
}

// ModTime returns the modification time of the file or directory.
func (f *gcsFileInfo) ModTime() time.Time {
	return f.modTime
}

// IsDir reports whether the file information represents a directory.
func (f *gcsFileInfo) IsDir() bool {
	return f.isDir
}

// Sys returns underlying data source information for the file, always nil for
// gcsFileInfo.
func (f *gcsFileInfo) Sys() interface{} {
	return nil
}

// Owner returns the name of the file or directory owner in Google Cloud Storage.
func (f *gcsFileInfo) Owner() string {
	return ""
}

// Group returns the group associated with the gcsFileInfo.
func (f *gcsFileInfo) Group() string {
	return ""
}
