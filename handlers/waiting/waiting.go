package waiting

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if models.HasAccess(r, user) {
		return web.RedirectRoute("home")
	}

	return inertia.Render("Waiting", inertia.Props{"blocked": user.Access == models.AccessBlocked})
}
