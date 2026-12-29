package locales

import (
	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/locales"
	"app/models"
)

type UpdateLocale struct {
	Locale string `json:"locale"`
}

func (f *UpdateLocale) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Locale, rule.Required, rule.In(locales.All...)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateLocale]()
	if err != nil {
		return web.Fail(err)
	}

	if user := models.CurrentUser(r); user != nil {
		user.Locale = &form.Locale
		if err := model.Save(r, user); err != nil {
			return web.Fail(err)
		}
	}
	// Pages in the browser history are still in the old language.
	inertia.ClearHistory(r)

	return web.Back().WithCookie(cookie.Forever(locales.Cookie, form.Locale))
}
