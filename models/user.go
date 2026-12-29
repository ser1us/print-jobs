package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/services"
)

type UserAccess string

const (
	AccessPending  UserAccess = "pending"
	AccessApproved UserAccess = "approved"
	AccessBlocked  UserAccess = "blocked"
)

type User struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Email           string           `json:"email"`
	EmailVerifiedAt *time.Time       `json:"email_verified_at"`
	Password        *string          `json:"-"`
	RememberToken   *string          `json:"-"`
	Provider        *social.Provider `json:"-"`
	ProviderID      *string          `json:"-"`
	Access          UserAccess       `json:"access"`
	// IsAdmin is the role the owner gave. Check it with the IsAdmin function, which includes owners.
	IsAdmin bool `json:"-"`
	// Locale is the language the user picked, or nil to follow the browser.
	Locale    *string   `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// IsOwner reports whether the user is one of ADMIN_EMAILS. Only owners choose the other admins.
func IsOwner(ctx context.Context, user *User) bool {
	return user != nil && user.EmailVerifiedAt != nil && services.From(ctx).IsAdminEmail(user.Email)
}

// OwnerLocale is the language to write to the owner in.
func OwnerLocale(ctx context.Context) string {
	for _, email := range services.From(ctx).Admins {
		email = strings.ToLower(strings.TrimSpace(email))
		owner, err := model.Query[User]().WhereRaw("lower(email) = ?", email).First(ctx)
		if err == nil && owner.Locale != nil {
			return *owner.Locale
		}
	}

	return config.From(ctx).App.Locale
}

func IsAdmin(ctx context.Context, user *User) bool {
	return IsOwner(ctx, user) ||
		(user != nil && user.IsAdmin && user.EmailVerifiedAt != nil && user.Access == AccessApproved)
}

func HasAccess(ctx context.Context, user *User) bool {
	return user != nil && (user.Access == AccessApproved || IsAdmin(ctx, user))
}
