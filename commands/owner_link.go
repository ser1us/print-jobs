package commands

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/links"
	"app/models"
	"app/services"
)

// OwnerLink creates the accounts in ADMIN_EMAILS and prints links to set their passwords.
type OwnerLink struct {
	reset bool
}

func (*OwnerLink) Name() string { return "owner:link" }
func (*OwnerLink) Description() string {
	return "Print a link for each owner who has no password yet"
}

func (o *OwnerLink) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&o.reset, "reset", false, "Also print a link for owners who already have a password")
}

func (o *OwnerLink) Run(ctx context.Context, c *console.Console) error {
	for _, email := range services.From(ctx).Admins {
		email = strings.ToLower(strings.TrimSpace(email))
		if email == "" {
			continue
		}
		owner, err := findOrCreateOwner(ctx, email)
		if err != nil {
			return err
		}
		if owner.Password != nil && !o.reset {
			continue
		}
		link, err := links.Password(ctx, owner)
		if err != nil {
			return err
		}
		c.Line("Set the password for " + email + " here, within 7 days:")
		c.Line(link)
	}

	return nil
}

func findOrCreateOwner(ctx context.Context, email string) (*models.User, error) {
	owner, err := model.Query[models.User]().WhereRaw("lower(email) = ?", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		name, _, _ := strings.Cut(email, "@")
		owner = models.User{Name: name, Email: email, EmailVerifiedAt: new(date.Now(ctx)), Access: models.AccessApproved}

		return &owner, model.Create(ctx, &owner)
	}
	if err != nil || owner.EmailVerifiedAt != nil {
		return &owner, err
	}

	// Someone signed up with this address before it was an owner's, so their password must not work.
	owner.Password = nil
	owner.EmailVerifiedAt = new(date.Now(ctx))
	owner.Access = models.AccessApproved

	return &owner, model.Save(ctx, &owner)
}
