package auth

import (
	"crypto/subtle"

	error2 "github.com/yongjohnlee80/ddex-sftp/error"
)

const (
	PasswordAuthMethod Type = "password"
)

// PasswordAuth is a simple authentication type that uses username and password
// for credential validation.
type PasswordAuth struct {
	Base
}

// NewPasswordAuth creates a new PasswordAuth instance with the provided user
// and authentication options.
func NewPasswordAuth(user User, opts ...Option) Auth {
	auth := &PasswordAuth{}
	opts = append(opts, WithUser(user))
	return auth.WithOptions(opts...)
}

// WithOptions applies one or more authentication options to the PasswordAuth
// instance and returns the updated Auth.
func (a *PasswordAuth) WithOptions(opts ...Option) Auth {
	a.ApplyOptions(opts...)
	return a
}

// GetPassword retrieves the password from the authentication options of the
// PasswordAuth instance.
func (a *PasswordAuth) GetPassword() string {
	return a.Base.opts.GetPassword()
}

// GetName returns the username from the authentication options of the
// PasswordAuth instance.
func (a *PasswordAuth) GetName() string {
	return a.Base.opts.GetName()
}

// checkPassword validates the provided username and password using constant-time
// comparison to prevent timing attacks.
func (a *PasswordAuth) checkPassword(name, pass string) bool {
	return constantTimeEquals(a.GetName(), name) && constantTimeEquals(a.GetPassword(), pass)
}

// Authenticate validates the provided user credentials and returns an error
// if they are invalid.
func (a *PasswordAuth) Authenticate(cred User) error {
	if a.checkPassword(cred.GetName(), cred.GetPassword()) {
		return nil
	}
	return error2.InvalidCredentials
}

// GetAuthType returns the authentication type for the PasswordAuth instance.
func (a *PasswordAuth) GetAuthType() Type {
	return PasswordAuthMethod
}

// constantTimeEquals compares two strings in constant time to prevent timing
// attacks. It returns true if they are equal.
func constantTimeEquals(a, b string) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
