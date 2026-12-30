package actions

import (
	"context"
	"fmt"
	"log/slog"

	"go.laravel.com/lang"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
	"app/push"
)

// TellCustomer notifies the customer when a print has moved to a status that matters to them.
func TellCustomer(ctx context.Context, print *models.Print, before models.PrintStatus) {
	var title func(ctx context.Context) string
	delivery := print.DeliveryAddress != nil

	switch {
	case print.Status == before:
		return
	case print.Status == models.PrintQuoted:
		title = func(ctx context.Context) string { return lang.Get(ctx, "Your quote is ready") }
	case print.Status == models.PrintAccepted && (!before.NeedsPrice() || before == models.PrintQuoted):
		title = func(ctx context.Context) string { return lang.Get(ctx, "Your print is approved") }
	case print.Status == models.PrintDone && before != models.PrintCollected && !delivery:
		title = func(ctx context.Context) string { return lang.Get(ctx, "Your print is ready for pickup") }
	case print.Status == models.PrintCollected && delivery:
		title = func(ctx context.Context) string { return lang.Get(ctx, "Your print is on its way") }
	case print.Status == models.PrintDeclined:
		title = func(ctx context.Context) string { return lang.Get(ctx, "Your print was declined") }
	default:
		return
	}

	PushToCustomer(ctx, print, func(ctx context.Context) push.Message {
		body := print.Title
		if (print.Status == models.PrintAccepted || print.Status == models.PrintQuoted) && print.PriceRappen != nil {
			body += fmt.Sprintf(" · CHF %.2f", float64(*print.PriceRappen)/100)
		}

		return push.Message{Title: title(ctx), Body: body, Path: PrintPath(print)}
	})
}

// PushToCustomer notifies the customer, unless they did it themselves.
func PushToCustomer(ctx context.Context, print *models.Print, write func(ctx context.Context) push.Message) {
	if user := models.CurrentUser(ctx); user != nil && user.ID == print.UserID {
		return
	}
	customer, err := model.Find[models.User](ctx, print.UserID)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't find the customer to notify", "error", err)

		return
	}
	jobs.DispatchPush(ctx, &customer, write)
}

func PrintPath(print *models.Print) string {
	return fmt.Sprintf("/prints/%d", print.ID)
}
