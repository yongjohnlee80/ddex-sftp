package ddex_sftp

import (
	"fmt"

	"github.com/yongjohnlee80/ddex-sftp/auth"
	"github.com/yongjohnlee80/ddex-sftp/logger"
)

// NewSftpContextual creates a contextual logger with additional contextual
// data such as session ID and user information.
func NewSftpContextual[T logger.Severity](
	_l logger.Logger[T],
	name string,
	sessionID string,
	args ...any,
) logger.Logger[T] {
	ctx := make(map[string]any)
	if sessionID != "" {
		ctx[logger.ArgSessionID] = sessionID
	}
	if name != "" {
		ctx[logger.ArgContextName] = name
	}
	if len(args) > 0 {
		for i, arg := range args {
			if v, ok := arg.(auth.User); ok {
				ctx[logger.ArgUserName] = v.GetName()
				continue
			}
			key := fmt.Sprintf("Arg-%d", i)
			ctx[key] = arg
		}
	}
	return logger.NewWrapper[T](_l, ctx)
}
