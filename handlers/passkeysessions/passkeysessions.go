// Package passkeysessions logs people in with a passkey.
package passkeysessions

import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/passkeys"
)

type Login struct {
	Credential string `json:"credential"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Credential, rule.Required))
}

// Create sends the options that the browser needs to ask for a passkey.
func Create(r *web.Request) *web.Response {
	options, err := passkeys.BeginLogin(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(options)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := passkeys.Authenticate(r, form.Credential)
	if err != nil {
		slog.WarnContext(r, "couldn't log in with a passkey", "error", err)

		return web.Invalid("passkey", lang.Get(r, "That passkey didn't work. Try again or use your password."))
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/")
}
