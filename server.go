package ddex_sftp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"github.com/yongjohnlee80/ddex-sftp/auth"
	. "github.com/yongjohnlee80/ddex-sftp/logger"
)

// ServerOptions defines the configuration for the SFTP server.
type ServerOptions struct {
	// Auth is the authentication mechanism used by the server.
	Auth auth.Auth

	// Port is the port the server will listen on.
	Port int

	// HostKey is the SSH private key for the server.
	HostKey ssh.Signer

	// Driver is the storage backend.
	Driver DriverFactory

	// BatchHandler processes batches of messages and commits them upon
	// successful execution or returns an error if failed.
	BatchHandler BatchHandler
}

// Server represents an SFTP server.
type Server struct {
	// Options defines a set of configuration settings for customizing the
	// behavior of a component or application.
	Options *ServerOptions

	// logger is an instance of Logger used for logging server operations and
	// events.
	logger Logger[Severity]

	// ctx represents the context used for managing the lifecycle of the server
	// and connections.
	ctx context.Context

	// cancel is a function to cancel the context associated with the server,
	// stopping its operations gracefully.
	cancel context.CancelFunc

	// listener is the network listener used to accept incoming connections for
	// the SFTP server.
	listener net.Listener
}

// NewServer creates a new SFTP server with the provided options.
func NewServer(
	logger Logger[Severity],
	opts *ServerOptions,
) (*Server, error) {
	if opts.Auth == nil {
		return nil, fmt.Errorf("auth is required")
	}

	return &Server{
		Options: opts,
		logger:  logger,
	}, nil
}

// Driver returns the DriverFactory implementation used as the storage backend
// for the server.
func (s *Server) Driver() DriverFactory {
	return s.Options.Driver
}

// BatchHandler returns the BatchHandler implementation defined in the server
// options.
func (s *Server) BatchHandler() BatchHandler {
	return s.Options.BatchHandler
}

// Close shuts down the server by canceling operations and closing the
// underlying network listener.
func (s *Server) Close() error {
	s.cancel()
	return s.listener.Close()
}

// ListenAndServe starts the SFTP server and listens for connections.
func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf(":%d", s.Options.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.listener = listener

	s.ctx, s.cancel = context.WithCancel(context.Background())
	defer s.cancel()

	LogInfo(s.logger, fmt.Sprintf("Listening on %s...", addr))

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.ctx.Done():
				return nil
			default:
				LogError(s.logger, err, "Error accepting connection")
				continue
			}
		}

		go s.handleConn(conn)
	}
}

// handleConn manages an incoming network connection, establishes an SSH session,
// and handles SFTP channel interactions.
func (s *Server) handleConn(conn net.Conn) {
	LogInfo(s.logger, fmt.Sprintf("Handling a new connection: %s", conn.RemoteAddr().String()))
	defer conn.Close()

	config := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			credential := auth.NewSimpleUser(c.User(), string(pass)).WithIPAddr(c.RemoteAddr().String())
			if err := s.Options.Auth.Authenticate(credential); err != nil {
				LogError(s.logger, err, "Failed to authenticate user by password")
				return nil, err
			}
			return nil, nil
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, pubKey ssh.PublicKey) (*ssh.Permissions, error) {
			pubKeyStr := string(ssh.MarshalAuthorizedKey(pubKey))
			credential := auth.NewSimpleUser(c.User(), "").
				WithPublicKey(pubKeyStr).
				WithIPAddr(c.RemoteAddr().String())
			if err := s.Options.Auth.Authenticate(credential); err != nil {
				LogError(s.logger, err, "Failed to authenticate user by ssh key")
				return nil, err
			}
			return nil, nil
		},
	}
	config.AddHostKey(s.Options.HostKey)

	sshConn, chans, reqs, err := ssh.NewServerConn(conn, config)
	if err != nil {
		LogError(s.logger, err, "Failed to perform SSH handshake")
		return
	}
	defer sshConn.Close()

	go ssh.DiscardRequests(reqs)

	for newChannel := range chans {
		if newChannel.ChannelType() != "session" {
			LogWarning(s.logger,
				errors.New("unknown channel type"),
				fmt.Sprintf("Unknown channel type: %s", newChannel.ChannelType()),
			)
			newChannel.Reject(ssh.UnknownChannelType, "unknown channel type")
			continue
		}

		channel, requests, err := newChannel.Accept()
		if err != nil {
			LogWarning(s.logger, err, "Could not accept channel")
			continue
		}

		go func(in <-chan *ssh.Request) {
			for req := range in {
				ok := false
				switch req.Type {
				case "subsystem":
					if string(req.Payload[4:]) == "sftp" {
						ok = true
					}
				}
				req.Reply(ok, nil)
			}
		}(requests)

		handlers, err := s.createHandlers(sshConn.User())
		if err != nil {
			LogError(s.logger, err, "Failed to create conn handlers")
			continue
		}

		LogInfo(s.logger, fmt.Sprintf("Handling SFTP session for user %s", sshConn.User()))
		func() {
			defer func() {
				if err := recover(); err != nil {
					LogError(s.logger, fmt.Errorf("%v", err), "SFTP server panicked")
				}
			}()

			isEOF := func(err error) bool {
				return err == io.EOF || errors.New("unexpected EOF").Error() == err.Error()
			}

			server := sftp.NewRequestServer(channel, *handlers)
			defer server.Close()
			if err = server.Serve(); err != nil && !isEOF(err) {
				LogError(s.logger, err, "SFTP server completed with error")
			}
		}()
	}
}

// createHandlers creates and returns sftp.Handlers configured for the specified
// username.
func (s *Server) createHandlers(username string) (*sftp.Handlers, error) {
	user, err := s.Options.Auth.GetUser(username)
	if err != nil {
		LogError(s.logger, err, "Failed to get user")
		return nil, err
	}
	sess, err := NewSession(s, user.GetName(), user.GetRootPath())
	if err != nil {
		LogError(s.logger, err, "Failed to create session")
		return nil, err
	}

	return &sftp.Handlers{
		FileGet:  sess,
		FilePut:  sess,
		FileCmd:  sess,
		FileList: sess,
	}, nil
}
