package auth

// Type represents the type of authentication mechanism used in the system.
type Type string

// Auth defines the interface for implementing authentication mechanisms in the
// server.
type Auth interface {
	// Authenticate validates the credentials provided by the client and returns
	// an error if authentication fails.
	Authenticate(cred User) error

	// WithOptions applies the provided authentication options and returns an
	// updated Auth instance.
	WithOptions(opts ...Option) Auth

	// GetAuthType returns the type of authentication mechanism implemented
	// by the Auth instance.
	GetAuthType() Type

	// GetUser retrieves and returns a User object by the provided name or
	// an error if the user does not exist.
	GetUser(name string) (User, error)
}
