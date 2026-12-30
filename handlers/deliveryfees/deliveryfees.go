// Package deliveryfees lets admins set what a parcel costs by its weight.
package deliveryfees

import (
	"context"
	"math"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Zone      models.DeliveryZone `json:"zone"`
	Kilograms float64             `json:"kilograms"`
	Price     *float64            `json:"price"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Zone, rule.Required, rule.In(models.ZoneDomestic, models.ZoneAbroad)),
		rule.Field(&f.Kilograms, rule.Required, rule.Min(0.01), rule.Max(1000)),
		rule.Field(&f.Price, rule.Required, rule.Min(0), rule.Max(1000)),
	)
}

func Index(r *web.Request) *web.Response {
	fees, err := models.DeliveryFees(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("DeliveryFees", inertia.Props{"fees": fees})
}

func Store(r *web.Request) *web.Response {
	return save(r, &models.DeliveryFee{}, model.Create[models.DeliveryFee])
}

func Update(r *web.Request) *web.Response {
	fee, err := model.FromRoute[models.DeliveryFee](r)
	if err != nil {
		return web.Fail(err)
	}

	return save(r, &fee, model.Save[models.DeliveryFee])
}

func save(
	r *web.Request, fee *models.DeliveryFee, write func(context.Context, *models.DeliveryFee) error,
) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	fee.Zone = form.Zone
	fee.MaxGrams = int64(math.Round(form.Kilograms * 1000))
	fee.Rappen = int64(math.Round(*form.Price * 100))

	taken, err := model.Query[models.DeliveryFee]().WhereEq("zone", fee.Zone).WhereEq("max_grams", fee.MaxGrams).
		Where("id", "<>", fee.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("kilograms", lang.Get(r, "There is already a fee for this weight."))
	}
	if err := write(r, fee); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	fee, err := model.FromRoute[models.DeliveryFee](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &fee); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
