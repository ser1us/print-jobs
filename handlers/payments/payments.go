// Package payments confirms that a print is paid.
package payments

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return save(r, new(date.Now(r)))
}

func Destroy(r *web.Request) *web.Response {
	return save(r, nil)
}

func save(r *web.Request, paidAt *time.Time) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ReviewPrint(&print)); err != nil {
		return web.Fail(err)
	}
	if paidAt != nil && (!print.Status.NeedsPrice() || print.PriceRappen == nil) {
		return web.Invalid("price", lang.Get(r, "Set the final price first."))
	}
	if paidAt != nil && print.Status == models.PrintQuoted {
		return web.Invalid("price", lang.Get(r, "The customer has to accept the quote first."))
	}
	if paidAt != nil && print.PaidAt != nil {
		return web.Back()
	}

	print.PaidAt = paidAt
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
