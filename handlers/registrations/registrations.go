package registrations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	if services.From(r).InviteOnly {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Register", inertia.Props{"email": nil})
}

func Store(r *web.Request) *web.Response {
	if services.From(r).InviteOnly {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}
	if services.From(r).IsAdminEmail(form.Email) {
		return web.Invalid("email", lang.Get(r, "You can't sign up with this address."))
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Email: form.Email, Password: &hashed}
	if err := actions.RegisterUser(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
