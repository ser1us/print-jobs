// Package access keeps people out until an admin has approved them.
package access

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Approved sends people without an approved account to the waiting page.
type Approved struct{}

func (Approved) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.HasAccess(r, models.CurrentUser(r)) {
		return web.RedirectRoute("waiting")
	}

	return next(r)
}

// Admin hides a route from everyone but admins.
type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.IsAdmin(r, models.CurrentUser(r)) {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// Owner hides a route from everyone but the owners.
type Owner struct{}

func (Owner) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.IsOwner(r, models.CurrentUser(r)) {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
