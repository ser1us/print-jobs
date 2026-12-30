package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Login", inertia.Props{
		"devLogin":   config.From(r).App.Env == config.Local,
		"inviteOnly": services.From(r).InviteOnly,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/")
}

type Logout struct {
	// PushEndpoint is this browser's push subscription. The next person here mustn't get its notifications.
	PushEndpoint *string `json:"push_endpoint"`
}

func (f *Logout) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PushEndpoint, rule.Max(2000)))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Logout]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PushEndpoint != nil {
		_, err := model.Query[models.PushSubscription]().
			WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("endpoint", *form.PushEndpoint).Delete(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
