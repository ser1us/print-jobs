// Package filamentchoices lets admins pick the filaments of a print that somebody sent.
package filamentchoices

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateFilaments struct {
	// FilamentIDs holds one filament for each colour of the model.
	FilamentIDs []int64 `json:"filament_ids"`
}

func (f *UpdateFilaments) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.FilamentIDs, rule.Required, rule.Max(64)))
}

func Update(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ReviewPrint(&print)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateFilaments]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(models.QueuedStatuses, print.Status) {
		return web.Invalid("filament_ids", lang.Get(r, "This print is no longer waiting for its filament."))
	}

	printers, err := models.Printers(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.ChooseFilaments(r, &print, form.FilamentIDs, printers); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
