package models

import "time"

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
