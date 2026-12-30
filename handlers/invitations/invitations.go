// Package invitations lets invited people sign up through their one-time link.
package invitations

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

type Acceptance struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *Acceptance) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	invite, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Register", inertia.Props{"email": invite.Email})
}

func Store(r *web.Request) *web.Response {
	invite, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Acceptance]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Password: &hashed}
	if err := actions.AcceptInvite(r, invite, &user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func find(r *web.Request) (*models.Invite, error) {
	invite, err := model.FromRoute[models.Invite](r)
	if err != nil {
		return nil, err
	}
	taken, err := model.Query[models.User]().WhereEq("email", invite.Email).Exists(r)
	if err != nil {
		return nil, err
	}
	if taken || r.PathValue("stamp") != links.InviteStamp(&invite) {
		return nil, &web.Error{Status: http.StatusForbidden}
	}

	return &invite, nil
}
