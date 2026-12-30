package actions

import (
	"context"

	"go.laravel.com/hash"
	"go.laravel.com/lang"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
)

// RegisterUser creates an account that waits for approval, and tells the owner.
func RegisterUser(ctx context.Context, user *models.User) error {
	user.Access = models.AccessPending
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

// AcceptInvite creates an approved account and uses up the invite.
func AcceptInvite(ctx context.Context, invite *models.Invite, user *models.User) error {
	user.Email = invite.Email
	user.Access = models.AccessApproved
	if err := model.Create(ctx, user); err != nil {
		return err
	}

	return model.Delete(ctx, invite)
}

// SetPassword stores a new password, which also logs the user out and stops notifications everywhere.
func SetPassword(ctx context.Context, user *models.User, password string) error {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	user.Password = &hashed
	if err := model.Save(ctx, user); err != nil {
		return err
	}
	_, err = model.Query[models.PushSubscription]().WhereEq("user_id", user.ID).Delete(ctx)

	return err
}
