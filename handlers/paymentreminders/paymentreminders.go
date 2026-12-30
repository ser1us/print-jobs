package paymentreminders

import (
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

// Store reminds a customer of everything that is finished, but not paid.
func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	debts, err := actions.Debts(r)
	if err != nil {
		return web.Fail(err)
	}
	at := slices.IndexFunc(debts, func(debt actions.Debt) bool { return debt.UserID == user.ID })
	if at < 0 {
		return web.Invalid("reminder", lang.Get(r, "There's nothing left to pay."))
	}
	if !debts[at].Notifiable {
		return web.Invalid("reminder", lang.Get(r, "This person has no notifications turned on. Copy the message and send it yourself."))
	}

	jobs.DispatchPush(r, &user, debts[at].PushMessage)
	_, err = models.UnpaidPrints().WhereEq("user_id", user.ID).Update(r, db.Values{"payment_reminded_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
