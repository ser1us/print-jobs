// Package passkeys lets people manage their own passkeys.
package passkeys

import (
	"log/slog"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/passkeys"
)

type NewPasskey struct {
	Name       string `json:"name"`
	Credential string `json:"credential"`
}

func (f *NewPasskey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(50)),
		rule.Field(&f.Credential, rule.Required),
	)
}

// Create sends the options that the browser needs to make a passkey.
func Create(r *web.Request) *web.Response {
	options, err := passkeys.BeginRegistration(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(options)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPasskey]()
	if err != nil {
		return web.Fail(err)
	}
	if err := passkeys.Register(r, models.CurrentUser(r), form.Name, form.Credential); err != nil {
		slog.WarnContext(r, "couldn't add a passkey", "error", err)

		return web.Invalid("passkey", lang.Get(r, "The passkey couldn't be added. Please try again."))
	}
	inertia.Flash(r, "status", lang.Get(r, "Passkey added. You can use it the next time you log in."))

	return web.Back()
}

type Rename struct {
	Name string `json:"name"`
}

func (f *Rename) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(50)))
}

func Update(r *web.Request) *web.Response {
	passkey, err := model.FromRoute[models.Passkey](r)
	if err != nil {
		return web.Fail(err)
	}
	if passkey.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Rename]()
	if err != nil {
		return web.Fail(err)
	}

	passkey.Name = form.Name
	if err := model.Save(r, &passkey); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	passkey, err := model.FromRoute[models.Passkey](r)
	if err != nil {
		return web.Fail(err)
	}
	if passkey.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(r, &passkey); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
