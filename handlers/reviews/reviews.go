package reviews

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateReview struct {
	Status models.PrintStatus `json:"status"`
	Price  *float64           `json:"price"`
	// Delivery is added to the price.
	Delivery     *float64 `json:"delivery"`
	Paid         bool     `json:"paid"`
	TrackingCode *string  `json:"tracking_code"`
	Reason       *string  `json:"reason"`
}

func (f *UpdateReview) Rules() validation.Rules {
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
	form, err := r.Validate[UpdateReview]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Status.NeedsPrice() && form.Price == nil {
		return web.Invalid("price", lang.Get(r, "Set the final price before accepting this print."))
	}

	before := print.Status
	print.PriceRappen, print.DeliveryRappen = nil, nil
	if form.Price != nil {
		print.SetPrice(*form.Price, form.Delivery)
	}
	print.MoveTo(form.Status, form.Reason)
	if form.Paid && print.Status == models.PrintQuoted {
		return web.Invalid("paid", lang.Get(r, "The customer has to accept the quote first."))
	}
	print.TrackingCode = nil
	if form.TrackingCode != nil {
		print.Track(*form.TrackingCode)
	}
	switch {
	case !form.Paid:
		print.PaidAt = nil
	case print.PaidAt == nil:
		print.PaidAt = new(date.Now(r))
	}
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}
	actions.TellCustomer(r, &print, before)

	inertia.Flash(r, "status", lang.Get(r, "Saved."))

	return web.RedirectRoute("prints.show", &print)
}
