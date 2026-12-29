package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/admins"
	"app/handlers/devsessions"
	"app/handlers/invites"
	"app/handlers/locales"
	"app/handlers/meshes"
	"app/handlers/people"
	"app/handlers/printerchoices"
	"app/handlers/printfiles"
	"app/handlers/prints"
	"app/handlers/reorders"
	"app/handlers/reviews"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/statuses"
	"app/handlers/submissions"
	"app/handlers/waiting"
)

const maxUpload = 100 << 20

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)

		if cfg.App.Env == config.Local {
			route.Post("/dev-login", devsessions.Store)
		}
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/waiting", waiting.Show).Name("waiting")
	})

	route.Middleware(auth.Authenticate{}, access.Approved{}).Group(func(route *routing.Router) {
		route.Get("/", prints.Index).Name("home")
		route.Get("/prints/create", prints.Create)
		route.Post("/prints", prints.Store).
			Limits(web.Limits{Uploads: maxUpload}).
			Middleware(middleware.ThrottlePerHour(30))
		route.Get("/prints/{print}", prints.Show).Name("prints.show")
		route.Delete("/prints/{print}", prints.Destroy)

		route.Post("/prints/{print}/submission", submissions.Store)
		route.Post("/prints/{print}/reorder", reorders.Store).Middleware(middleware.ThrottlePerHour(30))
		route.Put("/prints/{print}/printer", printerchoices.Update)
		route.Put("/prints/{print}/review", reviews.Update)
		route.Put("/prints/{print}/status", statuses.Update)
		route.Get("/prints/{print}/mesh", meshes.Show)
		route.Get("/prints/{print}/file", printfiles.Show)
		route.Post("/prints/{print}/file", printfiles.Store).
			Limits(web.Limits{Uploads: maxUpload}).
			Middleware(middleware.ThrottlePerHour(30))
	})

	route.Middleware(auth.Authenticate{}, access.Admin{}).Group(func(route *routing.Router) {
		route.Get("/people", people.Index)
		route.Put("/people/{user}", people.Update)
		route.Post("/invites", invites.Store)
		route.Delete("/invites/{invite}", invites.Destroy)
	})

	route.Middleware(auth.Authenticate{}, access.Owner{}).Group(func(route *routing.Router) {
		route.Put("/people/{user}/admin", admins.Store)
		route.Delete("/people/{user}/admin", admins.Destroy)
	})

	route.Put("/locale", locales.Update)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
