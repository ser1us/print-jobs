package printerchoices

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/printers"
)

type UpdatePrinter struct {
	Printer *string `json:"printer"`
}

func (f *UpdatePrinter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Printer, rule.In(printers.IDs()...)))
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

	print.Printer = form.Printer
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
