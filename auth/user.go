package auth

// User represents an interface for entities that provide access to a log in
// username and password
type User interface {
	// GetName retrieves and returns the name associated with the current
	// instance as a string.
	GetName() string

	// GetPassword retrieves the password associated with the user for
	// authentication purposes.
	GetPassword() string

	// GetPublicKey retrieves the public key associated with the user
	// for authentication purposes.
	GetPublicKey() string

	// GetRootPath retrieves and returns the root path associated with the user
	// as a string.
	GetRootPath() string

	// GetIPAddr retrieves and returns the IP address associated with the user
	GetIPAddr() []string
}

// SimpleUser represents a user with a name and password for identification.
type SimpleUser struct {
	name      string
	password  string
	publicKey string
	rootPath  string
	ipAddress []string
}

// NewSimpleUser creates and returns a pointer to a SimpleUser with the provided
// name and password.
func NewSimpleUser(name, password string) *SimpleUser {
	return &SimpleUser{
		name:     name,
		password: password,
		rootPath: name,
	}
}

// WithPublicKey sets the public key for the SimpleUser and returns the updated
// SimpleUser instance.
func (u *SimpleUser) WithPublicKey(publicKey string) *SimpleUser {
	u.publicKey = publicKey
	return u
}

// WithRootPath sets the root path for the SimpleUser and returns the updated
// instance.
func (u *SimpleUser) WithRootPath(rootPath string) *SimpleUser {
	u.rootPath = rootPath
	return u
}

// WithIPAddr sets the list of IP addresses for the SimpleUser and returns the
// updated SimpleUser instance.
func (u *SimpleUser) WithIPAddr(ipAddr ...string) *SimpleUser {
	u.ipAddress = ipAddr
	return u
}

// GetName returns the name of the SimpleUser as a string.
func (u *SimpleUser) GetName() string {
	return u.name
}

// GetPassword returns the password of the SimpleUser as a string.
func (u *SimpleUser) GetPassword() string {
	return u.password
}

// GetPublicKey returns the public keys of the SimpleUser as a slice of strings.
func (u *SimpleUser) GetPublicKey() string {
	return u.publicKey
}

// GetRootPath retrieves the root path associated with the SimpleUser instance.
func (u *SimpleUser) GetRootPath() string {
	return u.rootPath
}

// GetIPAddr returns the list of IP addresses associated with the SimpleUser.
func (u *SimpleUser) GetIPAddr() []string {
	return u.ipAddress
}
