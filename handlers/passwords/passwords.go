// Package passwords lets people set a new password through a one-time link.
package passwords

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/links"
	"app/models"
)

type NewPassword struct {
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Edit(r *web.Request) *web.Response {
	user, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Password", inertia.Props{"email": user.Email})
}

func Update(r *web.Request) *web.Response {
	user, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func find(r *web.Request) (*models.User, error) {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return nil, err
	}
	if r.PathValue("stamp") != links.PasswordStamp(&user) {
		return nil, &web.Error{Status: http.StatusForbidden}
	}

	return &user, nil
}
