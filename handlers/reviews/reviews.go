package reviews

import (
	"math"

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
	Paid   bool               `json:"paid"`
	Reason *string            `json:"reason"`
}

func (f *UpdateReview) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.ReviewStatuses...)),
		rule.Field(&f.Price, rule.Min(0), rule.Max(10000)),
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
	print.MoveTo(form.Status, form.Reason)
	print.PriceRappen = nil
	if form.Price != nil {
		print.PriceRappen = new(int64(math.Round(*form.Price * 100)))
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
