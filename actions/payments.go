package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
	"app/push"
)

// Debt is what one customer still has to pay for finished prints.
type Debt struct {
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	Rappen     int64      `json:"rappen"`
	Prints     []DebtItem `json:"prints"`
	RemindedAt *time.Time `json:"reminded_at"`
	// Notifiable is false when the customer has no browser with notifications.
	Notifiable bool `json:"notifiable"`
	// Message is a reminder to send by chat, in the customer's language.
	Message string `json:"message"`

	user *models.User
}

type DebtItem struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Rappen int64  `json:"rappen"`
}

// Debts lists who still has to pay, except the current user.
func Debts(ctx context.Context) ([]Debt, error) {
	prints, err := models.UnpaidPrints().With("user").Where("user_id", "<>", models.CurrentUser(ctx).ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	subscriptions, err := model.Query[models.PushSubscription]().Get(ctx)
	if err != nil {
		return nil, err
	}
	notifiable := map[int64]bool{}
	for _, subscription := range subscriptions {
		notifiable[subscription.UserID] = true
	}

	debts := []Debt{}
	index := map[int64]int{}
	for _, print := range prints {
		at, ok := index[print.UserID]
		if !ok {
			at = len(debts)
			index[print.UserID] = at
			debts = append(debts, Debt{
				UserID: print.UserID, Name: print.User.Name, Notifiable: notifiable[print.UserID], user: print.User,
			})
		}
		debt := &debts[at]
		debt.Rappen += *print.PriceRappen
		debt.Prints = append(debt.Prints, DebtItem{ID: print.ID, Title: print.Title, Rappen: *print.PriceRappen})
		if reminded := print.PaymentRemindedAt; reminded != nil && (debt.RemindedAt == nil || reminded.After(*debt.RemindedAt)) {
			debt.RemindedAt = reminded
		}
	}
	for i := range debts {
		debts[i].Message = debts[i].chatMessage(ctx)
	}

	return debts, nil
}

// PushMessage is written in the language of ctx.
func (d *Debt) PushMessage(ctx context.Context) push.Message {
	return push.Message{
		Title: lang.Get(ctx, "A payment is still open"),
		Body:  d.price() + " · " + d.titles(),
		Path:  d.path(),
	}
}

func (d *Debt) chatMessage(ctx context.Context) string {
	locale := config.From(ctx).App.Locale
	if d.user.Locale != nil {
		locale = *d.user.Locale
	}

	return lang.Get(lang.WithLocale(ctx, locale), "Hi :name, there's still :price open for :titles. You can pay here: :link",
		"name", d.Name, "price", d.price(), "titles", d.titles(), "link", urls.To(ctx, d.path()))
}

func (d *Debt) price() string {
	return fmt.Sprintf("CHF %.2f", float64(d.Rappen)/100)
}

func (d *Debt) titles() string {
	titles := make([]string, len(d.Prints))
	for i, print := range d.Prints {
		titles[i] = print.Title
	}

	return strings.Join(titles, ", ")
}

func (d *Debt) path() string {
	if len(d.Prints) == 1 {
		return fmt.Sprintf("/prints/%d", d.Prints[0].ID)
	}

	return "/"
}
