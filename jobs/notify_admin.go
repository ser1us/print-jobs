package jobs

import (
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/lang"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/homeassistant"
	"app/models"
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

// DispatchNotifyAdmin queues a notification, written in the owner's language. A failure is only
// logged, because it must never stop a customer's request.
func DispatchNotifyAdmin(ctx context.Context, write func(ctx context.Context) NotifyAdmin) {
	if !services.From(ctx).HomeAssistant.Enabled() {
		return
	}
	if _, err := queue.Dispatch(ctx, write(lang.WithLocale(ctx, models.OwnerLocale(ctx)))); err != nil {
		slog.ErrorContext(ctx, "couldn't queue a notification", "error", err)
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
