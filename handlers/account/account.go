package account

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateName struct {
	Name string `json:"name"`
}

func (f *UpdateName) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Edit(*web.Request) *web.Response {
	return inertia.Render("Account", nil)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateName]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	user.Name = form.Name
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", lang.Get(r, "Saved."))

	return web.Back()
}

func SetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", lang.Get(r, "Your password is changed. You're logged out on your other devices."))

	return web.Back()
}
