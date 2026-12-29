package actions

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
)

// RegisterUser creates the account, approved right away when its address was invited.
func RegisterUser(ctx context.Context, user *models.User) error {
	user.Access = models.AccessPending

	invite, err := model.Query[models.Invite]().WhereEq("email", strings.ToLower(user.Email)).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		if err := model.Create(ctx, user); err != nil {
			return err
		}
		if !models.IsAdmin(ctx, user) {
			jobs.DispatchNotifyAdmin(ctx, func(ctx context.Context) jobs.NotifyAdmin {
				return jobs.NotifyAdmin{
					Title:   lang.Get(ctx, "New sign-up"),
					Message: lang.Get(ctx, ":name is waiting for approval.", "name", user.Name),
					Path:    "/people",
				}
			})
		}

		return nil
	}
	if err != nil {
		return err
	}

	user.Access = models.AccessApproved
	if err := model.Create(ctx, user); err != nil {
		return err
	}

	return model.Delete(ctx, &invite)
}
