package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Comment struct {
	ID        int64     `json:"id"`
	PrintID   int64     `json:"-"`
	UserID    int64     `json:"-"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`

	// User stays out of the JSON, because customers mustn't see an admin's email address.
	User  *User  `json:"-" model:"belongs_to"`
	Print *Print `json:"-" model:"belongs_to"`
}

// CommentOnPrint is allowed for the customer and the admins once the print is sent.
func CommentOnPrint(print *Print) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if err := ViewPrint(print)(ctx, user); err != nil {
			return err
		}

		return auth.Allow(print.Status != PrintDraft)
	}
}

func DeleteComment(comment *Comment) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != comment.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
