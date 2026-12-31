// Package quotes lets customers accept or turn down the price of a print.
package quotes

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type Answer struct {
	Accepted *bool `json:"accepted"`
	// PriceRappen is the price that the customer saw, because it may have changed since.
	PriceRappen *int64 `json:"price_rappen"`
}

func (f *Answer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Accepted, rule.Required),
		rule.Field(&f.PriceRappen, rule.Required),
	)
}

func Update(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.AnswerQuote(&print)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Answer]()
	if err != nil {
		return web.Fail(err)
	}
	if print.PriceRappen == nil || *print.PriceRappen != *form.PriceRappen {
		return web.Invalid("price_rappen", lang.Get(r, "The price has changed. Take another look."))
	}

	if *form.Accepted {
		print.QuoteAcceptedRappen = print.PriceRappen
		print.MoveTo(models.PrintAccepted, nil)
		inertia.Flash(r, "status", lang.Get(r, "Thanks! Your print is in the queue."))
	} else {
		print.QuoteDeclined = true
		// Whatever they accepted before, they want to be asked again after a no.
		print.QuoteRequested, print.QuoteAcceptedRappen = true, nil
		print.MoveTo(models.PrintDeclined, nil)
		inertia.Flash(r, "status", lang.Get(r, "You turned down the quote."))
	}
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}
	tellAdmins(r, &print)

	return web.RedirectRoute("prints.show", &print)
}

func tellAdmins(ctx context.Context, print *models.Print) {
	user := models.CurrentUser(ctx)
	if models.IsOwner(ctx, user) {
		return
	}
	jobs.DispatchNotifyAdmin(ctx, func(ctx context.Context) jobs.NotifyAdmin {
		title := lang.Get(ctx, "Quote accepted")
		if print.QuoteDeclined {
			title = lang.Get(ctx, "Quote turned down")
		}

		return jobs.NotifyAdmin{Title: title, Message: user.Name + ": " + print.Title, Path: actions.PrintPath(print)}
	})
}
