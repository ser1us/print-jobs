// Package links makes the one-time links that an admin passes on, because the app sends no email.
package links

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"go.laravel.com/urls"

	"app/models"
)

const (
	passwordLifetime = 7 * 24 * time.Hour
	inviteLifetime   = 30 * 24 * time.Hour
)

// Password links to the page where the user sets a new password.
func Password(ctx context.Context, user *models.User) (string, error) {
	return urls.TemporarySignedRoute(ctx, "passwords.edit", passwordLifetime, "user", user.ID, "stamp", PasswordStamp(user))
}

// PasswordStamp changes with the password, so a link stops working once it has been used.
func PasswordStamp(user *models.User) string {
	return stamp(user.Email, user.AuthPassword())
}

// Invite links to the sign-up page of an invited person.
func Invite(ctx context.Context, invite *models.Invite) (string, error) {
	return urls.TemporarySignedRouteUntil(ctx, "invitations.show", invite.CreatedAt.Add(inviteLifetime), "invite", invite.ID, "stamp", InviteStamp(invite))
}

// InviteStamp tells an invite from a later one that got the same ID.
func InviteStamp(invite *models.Invite) string {
	return stamp(invite.Email, strconv.FormatInt(invite.CreatedAt.Unix(), 10))
}

func stamp(first, second string) string {
	sum := sha256.Sum256([]byte(first + "\n" + second))

	return hex.EncodeToString(sum[:8])
}
