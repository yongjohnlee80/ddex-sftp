package ddex_sftp

import (
	"context"
	"time"
)

// Context represents the execution context carrying request-specific data and
// a base context for cancellations or deadlines.
type Context struct {
	// ctx is the underlying context supporting cancellations, deadlines,
	// and value storage.
	ctx context.Context

	// Sess stores a reference to the current session associated with the context.
	Sess *Session

	// Cmd stores the command associated with the current context execution.
	Cmd string

	// Param holds the command parameter string associated with the current
	// request in the context.
	Param string
}

// NewContext creates a new Context with the provided base context, session,
// command, parameter, and additional data.
func NewContext(
	ctx context.Context,
	sess *Session,
	cmd, param string,
) *Context {
	return &Context{
		ctx:   ctx,
		Sess:  sess,
		Cmd:   cmd,
		Param: param,
	}
}

// Deadline returns the time when the context will be canceled, if a deadline is
// set, along with a boolean indicating its presence.
func (c *Context) Deadline() (deadline time.Time, ok bool) {
	return c.ctx.Deadline()
}

// Done returns a channel that's closed when the context is canceled or its
// deadline expires.
func (c *Context) Done() <-chan struct{} {
	return c.ctx.Done()
}

// Err returns a non-nil error if the context is canceled or exceeds its
// deadline; otherwise, it returns nil.
func (c *Context) Err() error {
	return c.ctx.Err()
}

// Value retrieves the value associated with the provided key from the
// underlying context.
func (c *Context) Value(key any) any {
	return c.ctx.Value(key)
}
