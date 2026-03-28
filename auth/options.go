package auth

import (
	"fmt"
)

// Option defines a function signature used to modify authentication options
// within an Auth implementation.
type Option func(opts *Opts)

// Opts defines configuration options for authentication, including user
// credentials and optional rate limiting.
type Opts struct {
	User

	rateLimit int64
	// TODO: implement more relative options as required
}

// Base provides a foundational structure for managing authentication
// options within an authentication system.
type Base struct {
	opts Opts
}

// ApplyOptions applies one or more AuthOption functions to customize the
// AuthBase configuration options.
func (a *Base) ApplyOptions(opts ...Option) {
	for _, opt := range opts {
		opt(&a.opts)
	}
}

// GetUser retrieves a user by name from the AuthBase instance or
// returns an error if the username does not match the configured user.
func (a *Base) GetUser(name string) (User, error) {
	if a.opts.GetName() == name {
		return a.opts.User, nil
	}
	return nil, fmt.Errorf("user not found: %s", name)
}

// WithUser sets the User field in the AuthOpts configuration using the
// provided User instance.
func WithUser(u User) Option {
	return func(opts *Opts) {
		opts.User = u
	}
}

// WithRateLimit sets a rate limit for authentication attempts using the
// provided limit value.
func WithRateLimit(limit int64) Option {
	return func(opts *Opts) {
		opts.rateLimit = limit
	}
}
