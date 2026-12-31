// Package filamentchoices lets admins set the filaments that a print is really made of.
package filamentchoices

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// UpdateFilament sets one colour of the model, to a filament from Spoolman or to one described here.
type UpdateFilament struct {
	Slot       int    `json:"slot"`
	FilamentID *int64 `json:"filament_id"`
	Name       string `json:"name"`
	Material   string `json:"material"`
	Color      string `json:"color"`
}

func (f *UpdateFilament) Rules() validation.Rules {
	own := f.FilamentID == nil

	return validation.For(f,
		rule.Field(&f.Slot, rule.Min(0)),
		rule.Field(&f.Name, rule.When(own, rule.Required, rule.Max(100))),
		rule.Field(&f.Material, rule.When(own, rule.Required, rule.Max(50))),
		rule.Field(&f.Color, rule.When(own, rule.Required, rule.Regex(`^#[0-9a-f]{6}$`))),
	)
}

func Update(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ReviewPrint(&print)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateFilament]()
	if err != nil {
		return web.Fail(err)
	}

	if form.FilamentID != nil {
		err = actions.ReplaceFilament(r, &print, form.Slot, *form.FilamentID)
	} else {
		err = actions.ReplaceWithOwnFilament(r, &print, form.Slot, models.OwnFilament(form.Name, form.Material, form.Color))
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
