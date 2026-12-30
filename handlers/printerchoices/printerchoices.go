package printerchoices

import (
	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type UpdatePrinter struct {
	PrinterID *int64 `json:"printer_id"`
}

func (f *UpdatePrinter) Rules() validation.Rules {
	return validation.For(f)
}

func Update(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ReviewPrint(&print)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdatePrinter]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PrinterID != nil {
		known, err := model.Query[models.Printer]().WhereEq("id", *form.PrinterID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !known {
			return web.Invalid("printer_id", lang.Get(r, "This printer is gone. Pick another one."))
		}
	}

	print.PrinterID = form.PrinterID
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
