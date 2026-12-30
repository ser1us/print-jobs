// Package devsessions logs developers in without a password. Its route only exists when APP_ENV is local.
package devsessions

import (
	"database/sql"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewDevSession struct {
	Email string `json:"email"`
}

func (f *NewDevSession) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewDevSession]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if errors.Is(err, sql.ErrNoRows) {
		now := date.Now(r)
		user = models.User{Name: form.Email, Email: form.Email, EmailVerifiedAt: &now}
		err = actions.RegisterUser(r, &user)
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/")
}
