package jobs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/push"
)

// SendPush sends a notification to one browser, so that a retry can't repeat it in the others.
type SendPush struct {
	SubscriptionID int64
	Message        push.Message
}

func (SendPush) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j SendPush) Handle(ctx context.Context) error {
	subscription, err := model.Query[models.PushSubscription]().With("user").WhereEq("id", j.SubscriptionID).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !models.HasAccess(ctx, subscription.User) {
		return nil
	}

	err = push.Send(ctx, push.Subscription{
		Endpoint: subscription.Endpoint, P256dh: subscription.P256dh, Auth: subscription.Auth,
	}, j.Message)
	if errors.Is(err, push.ErrGone) {
		return model.Delete(ctx, &subscription)
	}

	return err
}
