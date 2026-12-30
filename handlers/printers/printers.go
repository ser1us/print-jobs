package printers

import (
	"strings"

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
	Serial string  `json:"serial"`
}

type listed struct {
	models.Printer
	Serial string `json:"serial"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Width, rule.Required, rule.Min(1), rule.Max(5000)),
		rule.Field(&f.Depth, rule.Required, rule.Min(1), rule.Max(5000)),
		rule.Field(&f.Height, rule.Required, rule.Min(1), rule.Max(5000)),
		rule.Field(&f.Colors, rule.Required, rule.Min(1), rule.Max(64)),
		rule.Field(&f.Serial, rule.Max(100)),
	)
}

func (f *Form) fill(printer *models.Printer) {
	printer.Name = f.Name
	printer.Width = f.Width
	printer.Depth = f.Depth
	printer.Height = f.Height
	printer.Colors = f.Colors
	printer.Serial = strings.TrimSpace(f.Serial)
}

func Index(r *web.Request) *web.Response {
	printers, err := models.Printers(r)
	if err != nil {
		return web.Fail(err)
	}

	list := make([]listed, len(printers))
	for i, printer := range printers {
		list[i] = listed{Printer: printer, Serial: printer.Serial}
	}

	return inertia.Render("Printers", inertia.Props{"printers": list, "loaded": inertia.Defer(loaded)})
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
