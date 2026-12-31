// Package pushoffers handles the banner that offers notifications.
package pushoffers

import (
	"go.laravel.com/web"

	"app/models"
)

// Destroy hides the banner for good, on all devices of the current user.
func Destroy(r *web.Request) *web.Response {
	if err := models.DeclinePush(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
