package ddex_sftp

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
)

// BatchHandler processes batches of messages and commits them upon successful
// execution or returns an error if failed.
type BatchHandler interface {
	BatchComplete(ctx *Context, msg []byte) error
}

// batchCompleteRegex matches filenames like "BatchComplete_20250116.xml"
// or "BatchComplete_ID12345.xml"
var batchCompleteRegex = regexp.MustCompile(`^BatchComplete_(.+)\.xml$`)

// GetBatchIDFromManifestMessage extracts the batch ID from a manifest filename
// if it matches the expected batch complete regex.
// Returns the ID and a success flag.
func GetBatchIDFromManifestMessage(filepath string) (string, bool) {
	filename := path.Base(filepath)
	matches := batchCompleteRegex.FindStringSubmatch(filename)
	if len(matches) == 2 {
		return matches[1], true
	}
	return "", false
}

// GetMessagesFromManifestMessage discovers all XML message files in the same
// directory tree as the manifest file, excluding the manifest itself.
func GetMessagesFromManifestMessage(ctx *Context, manifestFilepath string) ([]string, error) {
	if ctx == nil || ctx.Sess == nil {
		return nil, fmt.Errorf("failed to discover messages for manifest %s: invalid context", manifestFilepath)
	}
	if ctx.Sess.driver == nil {
		return nil, fmt.Errorf("failed to discover messages for manifest %s: missing session driver", manifestFilepath)
	}

	driver := ctx.Sess.driver
	rootPath := ctx.Sess.rootPath
	baseDir := path.Dir(manifestFilepath)

	messages := make([]string, 0)
	var walkDir func(dir string) error
	walkDir = func(dir string) error {
		return driver.ListDir(ctx, dir, func(fi os.FileInfo) error {
			child := path.Join(dir, fi.Name())

			if fi.IsDir() {
				return walkDir(child)
			}

			if path.Clean(child) == manifestFilepath || !strings.EqualFold(path.Ext(fi.Name()), ".xml") {
				return nil
			}

			messages = append(messages, path.Join(rootPath, child))
			return nil
		})
	}

	err := walkDir(baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to discover messages for manifest %s: %w", manifestFilepath, err)
	}

	sort.Strings(messages)
	return messages, nil
}
