// Package passkeys registers passkeys and logs people in with them.
package passkeys

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	registration = "passkey.registration"
	login        = "passkey.login"
	timeout      = 5 * time.Minute
)

var errNotStarted = errors.New("passkeys: the session has no challenge to answer")

// BeginRegistration returns the options for the browser to create a passkey for the user.
func BeginRegistration(r *web.Request, user *models.User) (json.RawMessage, error) {
	relyingParty, err := newRelyingParty(r)
	if err != nil {
		return nil, err
	}
	account, err := loadAccount(r, user)
	if err != nil {
		return nil, err
	}
	options, challenge, err := relyingParty.BeginRegistration(account,
		webauthn.WithExclusions(webauthn.Credentials(account.credentials).CredentialDescriptors()))
	if err != nil {
		return nil, err
	}

	return begin(r, registration, challenge, options)
}

// Register stores the passkey that the browser created.
func Register(r *web.Request, user *models.User, name, response string) error {
	relyingParty, err := newRelyingParty(r)
	if err != nil {
		return err
	}
	challenge, err := pullChallenge(r, registration)
	if err != nil {
		return err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes([]byte(response))
	if err != nil {
		return err
	}
	account, err := loadAccount(r, user)
	if err != nil {
		return err
	}
	credential, err := relyingParty.CreateCredential(account, challenge, parsed)
	if err != nil {
		return err
	}

	return model.Create(r, &models.Passkey{
		UserID:       user.ID,
		Name:         name,
		CredentialID: encodeID(credential.ID),
		Credential:   crypt.NewEncrypted(*credential),
	})
}

// BeginLogin returns the options for the browser to pick a passkey, without knowing who logs in.
func BeginLogin(r *web.Request) (json.RawMessage, error) {
	relyingParty, err := newRelyingParty(r)
	if err != nil {
		return nil, err
	}
	options, challenge, err := relyingParty.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, err
	}

	return begin(r, login, challenge, options)
}

// Authenticate returns the user whose passkey answered the challenge.
func Authenticate(r *web.Request, response string) (*models.User, error) {
	relyingParty, err := newRelyingParty(r)
	if err != nil {
		return nil, err
	}
	challenge, err := pullChallenge(r, login)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes([]byte(response))
	if err != nil {
		return nil, err
	}

	var passkey models.Passkey
	var user models.User
	credential, err := relyingParty.ValidateDiscoverableLogin(func(id, _ []byte) (webauthn.User, error) {
		passkey, err = model.Query[models.Passkey]().WhereEq("credential_id", encodeID(id)).First(r)
		if err != nil {
			return nil, err
		}
		user, err = model.Query[models.User]().Find(r, passkey.UserID)
		if err != nil {
			return nil, err
		}

		return &account{user: &user, credentials: []webauthn.Credential{passkey.Credential.Value}}, nil
	}, challenge, parsed)
	if err != nil {
		return nil, err
	}
	if credential.Authenticator.CloneWarning {
		return nil, errors.New("passkeys: the passkey may have been copied")
	}

	passkey.Credential = crypt.NewEncrypted(*credential)
	passkey.LastUsedAt = new(date.Now(r))

	return &user, model.Save(r, &passkey)
}

func newRelyingParty(ctx context.Context) (*webauthn.WebAuthn, error) {
	app := config.From(ctx).App
	address, err := url.Parse(app.URL)
	if err != nil {
		return nil, err
	}
	limit := webauthn.TimeoutConfig{Enforce: true, Timeout: timeout, TimeoutUVD: timeout}

	return webauthn.New(&webauthn.Config{
		RPID:          address.Hostname(),
		RPDisplayName: app.Name,
		RPOrigins:     []string{address.Scheme + "://" + address.Host},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			RequireResidentKey: protocol.ResidentKeyRequired(),
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			UserVerification:   protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{Login: limit, Registration: limit},
	})
}

func begin(r *web.Request, key string, challenge *webauthn.SessionData, options any) (json.RawMessage, error) {
	stored, err := json.Marshal(challenge)
	if err != nil {
		return nil, err
	}
	r.Session().Put(key, string(stored))

	return json.Marshal(options)
}

// pullChallenge also forgets the challenge, so each one can be answered once.
func pullChallenge(r *web.Request, key string) (webauthn.SessionData, error) {
	var challenge webauthn.SessionData
	stored, ok := r.Session().Pull[string](key)
	if !ok {
		return challenge, errNotStarted
	}

	return challenge, json.Unmarshal([]byte(stored), &challenge)
}

func encodeID(id []byte) string {
	return base64.RawURLEncoding.EncodeToString(id)
}
