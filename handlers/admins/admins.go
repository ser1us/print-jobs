// Package admins lets the owner share the admin role.
package admins

import (
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return set(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return set(r, false)
}

func set(r *web.Request, admin bool) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if admin && (user.Access != models.AccessApproved || user.EmailVerifiedAt == nil) {
		return web.Invalid("admin", lang.Get(r, "Approve this person first."))
	}

	user.IsAdmin = admin
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
