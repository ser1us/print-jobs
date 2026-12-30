package invites

import (
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type NewInvite struct {
	Email string `json:"email"`
}

func (f *NewInvite) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewInvite]()
	if err != nil {
		return web.Fail(err)
	}
	email := strings.ToLower(form.Email)

	taken, err := model.Query[models.User]().WhereRaw("lower(email) = ?", email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken || services.From(r).IsAdminEmail(email) {
		return web.Invalid("email", lang.Get(r, "This person already has an account."))
	}

	_, err = model.Query[models.Invite]().WhereEq("email", email).First(r)
	if errors.Is(err, sql.ErrNoRows) {
		err = model.Create(r, &models.Invite{Email: email})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	invite, err := model.FromRoute[models.Invite](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &invite); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
