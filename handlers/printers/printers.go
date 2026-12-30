package printers

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Name   string  `json:"name"`
	Width  float64 `json:"width"`
	Depth  float64 `json:"depth"`
	Height float64 `json:"height"`
	Colors int     `json:"colors"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Width, rule.Required, rule.Min(1), rule.Max(5000)),
		rule.Field(&f.Depth, rule.Required, rule.Min(1), rule.Max(5000)),
		rule.Field(&f.Height, rule.Required, rule.Min(1), rule.Max(5000)),
		rule.Field(&f.Colors, rule.Required, rule.Min(1), rule.Max(64)),
	)
}

func (f *Form) fill(printer *models.Printer) {
	printer.Name = f.Name
	printer.Width = f.Width
	printer.Depth = f.Depth
	printer.Height = f.Height
	printer.Colors = f.Colors
}

func Index(r *web.Request) *web.Response {
	printers, err := models.Printers(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Printers", inertia.Props{"printers": printers})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	var printer models.Printer
	form.fill(&printer)
	if err := model.Create(r, &printer); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	printer, err := model.FromRoute[models.Printer](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.fill(&printer)
	if err := model.Save(r, &printer); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	printer, err := model.FromRoute[models.Printer](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &printer); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
