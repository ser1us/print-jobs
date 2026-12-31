package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/account"
	"app/handlers/addresses"
	"app/handlers/admins"
	"app/handlers/commentreads"
	"app/handlers/comments"
	"app/handlers/deliveryfees"
	"app/handlers/devsessions"
	"app/handlers/filamentchoices"
	"app/handlers/invitations"
	"app/handlers/invites"
	"app/handlers/locales"
	"app/handlers/meshes"
	"app/handlers/passkeys"
	"app/handlers/passkeysessions"
	"app/handlers/passwordlinks"
	"app/handlers/passwords"
	"app/handlers/paymentreminders"
	"app/handlers/payments"
	"app/handlers/people"
	"app/handlers/printerchoices"
	"app/handlers/printers"
	"app/handlers/printfiles"
	"app/handlers/prints"
	"app/handlers/pushoffers"
	"app/handlers/pushsubscriptions"
	"app/handlers/quotes"
	"app/handlers/registrations"
	"app/handlers/reorders"
	"app/handlers/reviews"
	"app/handlers/searches"
	"app/handlers/sessions"
	"app/handlers/statistics"
	"app/handlers/statuses"
	"app/handlers/submissions"
	"app/handlers/unreadcomments"
	"app/handlers/waiting"
)

const maxUpload = 100 << 20

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Middleware(middleware.ThrottlePerMinute(20)).Group(func(route *routing.Router) {
			route.Post("/passkey-login/options", passkeysessions.Create)
			route.Post("/passkey-login", passkeysessions.Store)
		})
		route.Get("/register", registrations.Create)
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerHour(10))
		route.Middleware(middleware.ValidateSignature{}).Group(func(route *routing.Router) {
			route.Get("/invitations/{invite}/{stamp}", invitations.Show).Name("invitations.show")
			route.Post("/invitations/{invite}/{stamp}", invitations.Store)
		})

		if cfg.App.Env == config.Local {
			route.Post("/dev-login", devsessions.Store)
		}
	})

	route.Middleware(middleware.ValidateSignature{}).Group(func(route *routing.Router) {
		route.Get("/passwords/{user}/{stamp}", passwords.Edit).Name("passwords.edit")
		route.Post("/passwords/{user}/{stamp}", passwords.Update)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/waiting", waiting.Show).Name("waiting")
		route.Get("/account", account.Edit)
		route.Post("/addresses", addresses.Store)
		route.Put("/addresses/{address}", addresses.Update)
		route.Delete("/addresses/{address}", addresses.Destroy)
		route.Put("/account", account.Update)
		route.Put("/account/password", account.SetPassword)
		route.Post("/account/passkeys/options", passkeys.Create)
		route.Post("/account/passkeys", passkeys.Store)
		route.Put("/account/passkeys/{passkey}", passkeys.Update)
		route.Delete("/account/passkeys/{passkey}", passkeys.Destroy)
	})

	route.Middleware(auth.Authenticate{}, access.Approved{}).Group(func(route *routing.Router) {
		route.Get("/", prints.Index).Name("home")
		route.Get("/search", searches.Index)
		route.Get("/prints/create", prints.Create)
		route.Post("/prints", prints.Store).
			Limits(web.Limits{Uploads: maxUpload}).
			Middleware(middleware.ThrottlePerHour(30))
		route.Get("/prints/{print}", prints.Show).Name("prints.show")
		route.Delete("/prints/{print}", prints.Destroy)

		route.Post("/prints/{print}/submission", submissions.Store)
		route.Post("/prints/{print}/reorder", reorders.Store).Middleware(middleware.ThrottlePerHour(30))
		route.Put("/prints/{print}/quote", quotes.Update)
		route.Put("/prints/{print}/printer", printerchoices.Update)
		route.Put("/prints/{print}/filaments", filamentchoices.Update)
		route.Put("/prints/{print}/review", reviews.Update)
		route.Put("/prints/{print}/status", statuses.Update)
		route.Post("/prints/{print}/comments", comments.Store).Middleware(middleware.ThrottlePerMinute(20))
		route.Delete("/comments/{comment}", comments.Destroy)
		route.Post("/prints/{print}/reads", commentreads.Store)
		route.Delete("/unread-comments", unreadcomments.Destroy)
		route.Post("/push-subscriptions", pushsubscriptions.Store)
		route.Delete("/push-subscriptions", pushsubscriptions.Destroy)
		route.Delete("/push-offer", pushoffers.Destroy)
		route.Get("/prints/{print}/mesh", meshes.Show)
		route.Get("/prints/{print}/file", printfiles.Show)
		route.Post("/prints/{print}/file", printfiles.Store).
			Limits(web.Limits{Uploads: maxUpload}).
			Middleware(middleware.ThrottlePerHour(30))
	})

	route.Middleware(auth.Authenticate{}, access.Admin{}).Group(func(route *routing.Router) {
		route.Get("/statistics", statistics.Index)
		route.Get("/people", people.Index)
		route.Put("/people/{user}", people.Update)
		route.Post("/people/{user}/password-link", passwordlinks.Store)
		route.Post("/people/{user}/payment-reminder", paymentreminders.Store)
		route.Put("/prints/{print}/payment", payments.Store)
		route.Delete("/prints/{print}/payment", payments.Destroy)
		route.Get("/printers", printers.Index)
		route.Post("/printers", printers.Store)
		route.Put("/printers/{printer}", printers.Update)
		route.Delete("/printers/{printer}", printers.Destroy)
		route.Get("/delivery-fees", deliveryfees.Index)
		route.Post("/delivery-fees", deliveryfees.Store)
		route.Put("/delivery-fees/{delivery_fee}", deliveryfees.Update)
		route.Delete("/delivery-fees/{delivery_fee}", deliveryfees.Destroy)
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
