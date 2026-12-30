package passkeys

import (
	"context"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/model"

	"app/models"
)

type account struct {
	user        *models.User
	credentials []webauthn.Credential
}

func loadAccount(ctx context.Context, user *models.User) (*account, error) {
	passkeys, err := model.Query[models.Passkey]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	credentials := make([]webauthn.Credential, len(passkeys))
	for i, passkey := range passkeys {
		credentials[i] = passkey.Credential.Value
	}

	return &account{user: user, credentials: credentials}, nil
}

func (a *account) WebAuthnID() []byte                         { return []byte(a.user.AuthIdentifier()) }
func (a *account) WebAuthnName() string                       { return a.user.Email }
func (a *account) WebAuthnDisplayName() string                { return a.user.Name }
func (a *account) WebAuthnCredentials() []webauthn.Credential { return a.credentials }
