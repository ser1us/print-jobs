package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// PushSubscription is a browser that a user wants notifications in.
type PushSubscription struct {
	ID        int64
	UserID    int64
	Endpoint  string
	P256dh    string
	Auth      string
	CreatedAt time.Time
	UpdatedAt time.Time

	User *User `model:"belongs_to"`
}

// DeclinePush stops asking the user about notifications.
func DeclinePush(ctx context.Context, user *User) error {
	user.PushDeclinedAt = new(date.Now(ctx))

	return model.Save(ctx, user)
}
