package statuses

import (
	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateStatus struct {
	Status models.PrintStatus `json:"status"`
	Price  *float64           `json:"price"`
	// Delivery is added to the price.
	Delivery     *float64 `json:"delivery"`
	TrackingCode *string  `json:"tracking_code"`
	Reason       *string  `json:"reason"`
}

func (f *UpdateStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.ReviewStatuses...)),
		rule.Field(&f.Price, rule.Min(0), rule.Max(10000)),
		rule.Field(&f.Delivery, rule.Min(0), rule.Max(1000)),
		rule.Field(&f.TrackingCode, rule.Regex(`^[A-Za-z0-9. ]{8,40}$`)),
		rule.Field(&f.Reason, rule.Max(1000)),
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
	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Price != nil {
		print.SetPrice(*form.Price, form.Delivery)
	}
	if print.PriceRappen == nil && form.Status.NeedsPrice() {
		return web.Invalid("price", lang.Get(r, "Set the final price first."))
	}
	if form.TrackingCode != nil {
		print.Track(*form.TrackingCode)
	}
	before := print.Status
	print.MoveTo(form.Status, form.Reason)
	if print.PaidAt != nil && print.Status == models.PrintQuoted {
		return web.Invalid("price", lang.Get(r, "This print is already paid."))
	}
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}
	actions.TellCustomer(r, &print, before)

	return web.Back()
}
