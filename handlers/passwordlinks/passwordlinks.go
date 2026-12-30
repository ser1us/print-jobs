// Package passwordlinks lets admins help people who forgot their password.
package passwordlinks

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/links"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ResetPassword(&user)); err != nil {
		return web.Fail(err)
	}
	link, err := links.Password(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "link", link)

	return web.Back()
}
