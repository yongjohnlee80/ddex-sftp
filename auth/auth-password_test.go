package auth

import (
	"testing"

	"github.com/stretchr/testify/require"

	errs "github.com/yongjohnlee80/ddex-sftp/error"
)

type PasswordCredential struct {
	Username string
	Password string
}

func (p PasswordCredential) GetName() string {
	return p.Username
}

func (p PasswordCredential) GetPassword() string {
	return p.Password
}

func (p PasswordCredential) GetPublicKey() string {
	return ""
}

func (p PasswordCredential) GetRootPath() string {
	return ""
}

func (p PasswordCredential) GetIPAddr() []string {
	return nil
}

func TestPasswordAuth_Authenticate(t *testing.T) {
	t.Parallel()

	user := NewSimpleUser("admin", "123456")

	t.Run("Default", func(t *testing.T) {
		auth := NewPasswordAuth(user)

		err := auth.Authenticate(PasswordCredential{Username: "admin", Password: "123456"})
		require.NoError(t, err)
	})

	t.Run("Invalid password", func(t *testing.T) {
		auth := NewPasswordAuth(user)

		err := auth.Authenticate(PasswordCredential{Username: "admin", Password: ""})
		require.Error(t, err)
		require.ErrorIs(t, err, errs.InvalidCredentials)
	})
}
