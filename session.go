package ddex_sftp

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/google/uuid"
	"github.com/pkg/sftp"

	"github.com/yongjohnlee80/ddex-sftp/auth"
	errs "github.com/yongjohnlee80/ddex-sftp/error"
	. "github.com/yongjohnlee80/ddex-sftp/logger"
)

const (
	// CmdRead represensts sftp.FileReader interface command, ReadAt
	CmdRead  = "Read"
	CmdWrite = "Write"
	CmdPut   = "Put"

	// CmdSetStat and others represenst sftp.FileCmder interface commands
	CmdSetStat = "Setstat"
	CmdRename  = "Rename"
	CmdRmdir   = "Rmdir"
	CmdRemove  = "Remove"
	CmdMkdir   = "Mkdir"
	CmdSymlink = "Symlink"

	// CmdList and others represenst sftp.FileLister interface commands
	CmdList     = "List"
	CmdStat     = "Stat"
	CmdReadlink = "Readlink"
)

// Session represents an SFTP session.
type Session struct {
	Logger[Severity]

	// id is a unique identifier for the Session, used to distinguish it during
	// SFTP operations and logging.
	id string

	// user represents the username associated with the current SFTP session.
	user string

	// rootPath defines the root directory for the user's file operations within
	// the SFTP session.
	rootPath string

	// server refers to the associated SFTP server instance managing the session
	// and its operations.
	server *Server

	// driver provides the underlying driver implementation for handling SFTP
	// operations in the session.
	driver Driver
}

// NewSession initializes and returns a new SFTP session with the specified
// server, user, and rootPath details.
func NewSession(server *Server, user, rootPath string) (*Session, error) {
	id := uuid.New().String()
	l := NewSftpContextual(
		server.logger,
		"SftpSession",
		id,
		map[string]any{"user": user, "rootPath": rootPath},
	)

	d, err := server.Driver()(auth.NewSimpleUser(user, "").WithRootPath(rootPath))
	if err != nil {
		LogError(l, err, "Failed to initialize SFTP session")
		return nil, err
	}

	sess := &Session{
		id:       id,
		user:     user,
		rootPath: rootPath,
		server:   server,
		Logger:   l,
		driver:   d,
	}

	c, _ := sess.newContext("NewSession", "")
	if err = d.MakeDir(c, "/tmp"); err != nil {
		LogWarning(l, err, "Failed to create user's tmp directory")
	}

	return sess, nil
}

// newContext creates a new Context with the session, command, and parameter
// information for the current request.
func (s *Session) newContext(cmd string, param string) (*Context, Logger[Severity]) {
	l := NewSftpContextual(s.Logger, cmd, s.id, map[string]any{"param": param})
	return NewContext(context.Background(), s, cmd, param), l
}

// User returns the username associated with the current SFTP session.
func (s *Session) User() string {
	return s.user
}

// RootPath returns the root path associated with the current SFTP session.
func (s *Session) RootPath() string {
	return s.rootPath
}

// Filecmd implements sftp.FileCmder interface.
func (s *Session) Filecmd(r *sftp.Request) error {
	ctx, l := s.newContext(r.Method, r.Filepath)
	LogInfo(l, fmt.Sprintf("Executing %s on file %s", r.Method, r.Filepath))
	err := func(method string) error {
		switch r.Method {
		case CmdRename:
			return s.driver.Rename(ctx, r.Filepath, r.Target)
		case CmdRmdir:
			return s.driver.DeleteDir(ctx, r.Filepath)
		case CmdRemove:
			return s.driver.DeleteFile(ctx, r.Filepath)
		case CmdMkdir:
			return s.driver.MakeDir(ctx, r.Filepath)
		case CmdSetStat, CmdSymlink:
			return errs.OpUnsupported
		}
		return errs.InvalidOperation
	}(r.Method)
	if err != nil {
		LogError(l, err, fmt.Sprintf("Failed to execute %s on file %s", r.Method, r.Filepath))
		return err
	}

	return nil
}

// Filelist implements sftp.FileLister interface.
func (s *Session) Filelist(r *sftp.Request) (sftp.ListerAt, error) {
	ctx, l := s.newContext(r.Method, r.Filepath)
	LogInfo(l, fmt.Sprintf("Listing files in %s", r.Filepath))
	lister, err := func(method string) (sftp.ListerAt, error) {
		switch r.Method {
		case CmdList:
			var files []os.FileInfo
			err := s.driver.ListDir(ctx, r.Filepath, func(fi os.FileInfo) error {
				files = append(files, fi)
				return nil
			})
			if err != nil {
				return nil, err
			}
			return listerAt(files), nil
		case CmdStat:
			fi, err := s.driver.Stat(ctx, r.Filepath)
			if err != nil {
				return nil, err
			}
			return listerAt([]os.FileInfo{fi}), nil
		case CmdReadlink:
			return nil, errs.OpUnsupported
		}
		return nil, errs.InvalidOperation
	}(r.Method)
	if err != nil {
		LogError(l, err, fmt.Sprintf("Failed to list files in %s", r.Filepath))
		return nil, err
	}

	return lister, nil
}

// Fileread implements sftp.FileReader interface.
func (s *Session) Fileread(r *sftp.Request) (io.ReaderAt, error) {
	ctx, l := s.newContext(CmdRead, r.Filepath)
	LogInfo(l, fmt.Sprintf("Reading file %s", r.Filepath))
	return &readerAt{
		ctx:      ctx,
		session:  s,
		filepath: r.Filepath,
	}, nil
}

// Filewrite implements sftp.FileWriter interface.
func (s *Session) Filewrite(r *sftp.Request) (io.WriterAt, error) {
	ctx, l := s.newContext(CmdWrite, r.Filepath)
	LogInfo(l, fmt.Sprintf("Filewrite: Uploading file %s", r.Filepath))
	pr, pw := io.Pipe()

	var buf *bytes.Buffer
	var input io.Reader = pr

	// If this is a manifest, we "Tee" the pipe into a buffer while uploading
	// for Batch Complete Event trigger.
	if _, ok := GetBatchIDFromManifestMessage(r.Filepath); ok {
		buf = new(bytes.Buffer)
		input = io.TeeReader(pr, buf)
	}

	go func() {
		_, err := s.driver.PutFile(ctx, r.Filepath, input)
		if err != nil {
			pr.CloseWithError(err)
		} else {
			pr.Close()
		}
	}()

	return &writerAt{
		ctx:    ctx,
		pw:     pw,
		buf:    buf,
		logger: l,
	}, nil
}

// Fileput is called by the SFTP server for uploads.
// It satisfies the sftp.Handlers interface if we use the RequestServer.
func (s *Session) Fileput(r *sftp.Request) (io.WriterAt, error) {
	ctx, l := s.newContext(CmdPut, r.Filepath)
	LogInfo(l, fmt.Sprintf("Fileput: Uploading file %s", r.Filepath))
	pr, pw := io.Pipe()

	var buf *bytes.Buffer
	var input io.Reader = pr

	// If this is a manifest, we "Tee" the pipe into a buffer while uploading
	// for Batch Complete Event trigger.
	if _, ok := GetBatchIDFromManifestMessage(r.Filepath); ok {
		buf = new(bytes.Buffer)
		input = io.TeeReader(pr, buf)
	}

	go func() {
		_, err := s.driver.PutFile(ctx, r.Filepath, input)
		if err != nil {
			pr.CloseWithError(err)
		} else {
			pr.Close()
		}
	}()

	return &writerAt{
		ctx:    ctx,
		pw:     pw,
		buf:    buf,
		logger: l,
	}, nil
}

// listerAt is a slice of os.FileInfo used to implement the sftp.ListerAt
// interface for file listing operations.
type listerAt []os.FileInfo

// ListAt copies elements from the receiver starting at the specified offset
// into the provided slice and returns count and error.
func (l listerAt) ListAt(f []os.FileInfo, offset int64) (int, error) {
	if offset >= int64(len(l)) {
		return 0, io.EOF
	}
	n := copy(f, l[offset:])
	if n < len(f) {
		return n, io.EOF
	}
	return n, nil
}

// readerAt represents a structure that provides file reading capabilities for
// an SFTP session using io.ReaderAt.
type readerAt struct {
	ctx      *Context
	session  *Session
	filepath string
	rc       io.ReadCloser
	offset   int64
}

// ReadAt reads len(p) bytes into p starting at offset off from the file and
// returns the number of bytes read and any error.
func (r *readerAt) ReadAt(p []byte, off int64) (n int, err error) {
	// If we have a stream but it's at the wrong offset, close it so we can re-open
	if r.rc != nil && r.offset != off {
		r.rc.Close()
		r.rc = nil
	}

	// If no stream is open (first call or seek occurred), open it from the required offset
	if r.rc == nil {
		_, rc, err := r.session.driver.GetFile(r.ctx, r.filepath, off)
		if err != nil {
			return 0, err
		}
		r.rc = rc
		r.offset = off
	}

	n, err = r.rc.Read(p)
	r.offset += int64(n)
	return n, err
}

// Close closes the underlying resource and releases any associated resources.
func (r *readerAt) Close() error {
	return r.rc.Close()
}

// writerAt is a type that implements the io.WriterAt interface for writing data
// at specific offsets. It uses a PipeWriter for sequential writing and a map to
// manage out-of-order writes.
type writerAt struct {
	ctx     *Context
	pw      *io.PipeWriter
	offset  int64
	pending map[int64][]byte
	mu      sync.Mutex
	logger  Logger[Severity]
	buf     *bytes.Buffer
}

// WriteAt writes len(p) bytes from p to the underlying data stream at the
// specified offset off.
// If the write is sequential, it directly writes to the PipeWriter.
// Out-of-order writes are buffered until they can be written sequentially.
// Returns the number of bytes written and any error encountered.
func (w *writerAt) WriteAt(p []byte, off int64) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.pending == nil {
		w.pending = make(map[int64][]byte)
	}

	// If this is out of order, buffer it
	if off != w.offset {
		buf := make([]byte, len(p))
		copy(buf, p)
		w.pending[off] = buf
		return len(p), nil
	}

	// This is sequential, write it
	n, err = w.pw.Write(p)
	if err != nil {
		return n, err
	}
	w.offset += int64(n)

	// Check if we have subsequent buffered chunks that are now sequential
	for {
		next, ok := w.pending[w.offset]
		if !ok {
			break
		}
		delete(w.pending, w.offset)
		nNext, errNext := w.pw.Write(next)
		if errNext != nil {
			return n, errNext
		}
		w.offset += int64(nNext)
	}

	return len(p), nil
}

// Close terminates the writer, ensuring all operations are complete; returns
// an error if there are pending blocks.
func (w *writerAt) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if len(w.pending) > 0 {
		err := fmt.Errorf("closing writer with %d pending out-of-order blocks", len(w.pending))
		LogError(w.logger, err, "Closing writer with pending out-of-order blocks")
		return err
	}
	err := w.pw.Close()
	defer w.handleDdexBatch()
	return err
}

// handleDdexBatch processes a batch operation by invoking the batch handler and
// completes the batch if applicable.
func (w *writerAt) handleDdexBatch() error {
	if w.ctx == nil {
		LogWarning(w.logger, nil, "No context found in writer")
		return nil
	}
	handler := w.ctx.Sess.server.BatchHandler()
	if handler == nil {
		LogWarning(w.logger, nil, "No batch handler found in writer")
		return nil
	}

	if batchID, ok := GetBatchIDFromManifestMessage(w.ctx.Param); ok {
		LogInfo(w.logger, fmt.Sprintf("BatchComplete message received for Batch ID:%s", batchID))
		return handler.BatchComplete(w.ctx, w.buf.Bytes())
	}
	return nil
}
