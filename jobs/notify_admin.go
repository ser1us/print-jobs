package jobs

import (
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/homeassistant"
	"app/models"
	"app/push"
	"app/services"
)

type NotifyAdmin struct {
	Title   string
	Message string
	Path    string
}

func (NotifyAdmin) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j NotifyAdmin) Handle(ctx context.Context) error {
	return services.From(ctx).HomeAssistant.Notify(ctx, homeassistant.Notification{
		Title: j.Title, Message: j.Message, URL: phoneLink(urls.To(ctx, j.Path)),
	})
}

// DispatchNotifyAdmin queues a notification for the owner's phone and the browsers of the other
// admins, each in their language. A failure is only logged, because it must never stop a
// customer's request.
func DispatchNotifyAdmin(ctx context.Context, write func(ctx context.Context) NotifyAdmin) {
	if services.From(ctx).HomeAssistant.Enabled() {
		if _, err := queue.Dispatch(ctx, write(lang.WithLocale(ctx, models.OwnerLocale(ctx)))); err != nil {
			slog.ErrorContext(ctx, "couldn't queue a notification", "error", err)
		}
	}

	admins, err := models.Admins(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't find the admins to notify", "error", err)

		return
	}
	current := models.CurrentUser(ctx)
	for _, admin := range admins {
		if current != nil && current.ID == admin.ID {
			continue
		}
		DispatchPush(ctx, &admin, func(ctx context.Context) push.Message {
			notification := write(ctx)

			return push.Message{Title: notification.Title, Body: notification.Message, Path: notification.Path}
		})
	}
}

// DispatchPush queues a notification for each browser of the user, written in their language.
func DispatchPush(ctx context.Context, user *models.User, write func(ctx context.Context) push.Message) {
	subscriptions, err := model.Query[models.PushSubscription]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't read the push subscriptions", "error", err)

		return
	}
	locale := config.From(ctx).App.Locale
	if user.Locale != nil {
		locale = *user.Locale
	}
	for _, subscription := range subscriptions {
		job := SendPush{SubscriptionID: subscription.ID, Message: write(lang.WithLocale(ctx, locale))}
		if _, err := queue.Dispatch(ctx, job); err != nil {
			slog.ErrorContext(ctx, "couldn't queue a push notification", "error", err)
		}
	}
}

// phoneLink drops links to this computer, which a phone can't open.
func phoneLink(link string) string {
	parsed, err := url.Parse(link)
	if err != nil || parsed.Hostname() == "127.0.0.1" || strings.HasSuffix(parsed.Hostname(), "localhost") {
		return ""
	}

	return link
}
