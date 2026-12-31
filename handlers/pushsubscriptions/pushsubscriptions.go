package pushsubscriptions

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/push"
)

type NewSubscription struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

func (f *NewSubscription) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required, rule.Max(2000)),
		rule.Field(&f.P256dh, rule.Required, rule.Max(200)),
		rule.Field(&f.Auth, rule.Required, rule.Max(100)),
	)
}

// Settings is what the page needs to turn notifications on, and to see if they already are.
type Settings struct {
	Key       string   `json:"key"`
	Endpoints []string `json:"endpoints"`
	Declined  bool     `json:"declined"`
}

func SettingsFor(ctx context.Context, user *models.User) (Settings, error) {
	key, err := push.PublicKey(ctx)
	if err != nil {
		return Settings{}, err
	}
	subscriptions, err := model.Query[models.PushSubscription]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return Settings{}, err
	}
	settings := Settings{Key: key, Endpoints: make([]string, len(subscriptions)), Declined: user.PushDeclinedAt != nil}
	for i, subscription := range subscriptions {
		settings.Endpoints[i] = subscription.Endpoint
	}

	return settings, nil
}

// Store saves the browser for the current user, also when someone else used it before.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewSubscription]()
	if err != nil {
		return web.Fail(err)
	}
	if !(push.Subscription{Endpoint: form.Endpoint, P256dh: form.P256dh, Auth: form.Auth}).Valid() {
		return web.Invalid("endpoint", lang.Get(r, "This browser's notifications aren't supported."))
	}

	_, err = model.Upsert(r, []models.PushSubscription{{
		UserID: models.CurrentUser(r).ID, Endpoint: form.Endpoint, P256dh: form.P256dh, Auth: form.Auth,
	}}, []string{"endpoint"}, "user_id", "p256dh", "auth")
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type OldSubscription struct {
	Endpoint string `json:"endpoint"`
}

func (f *OldSubscription) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Endpoint, rule.Required, rule.Max(2000)))
}

// Destroy turns notifications off in a browser. Someone who does that isn't asked about them again.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[OldSubscription]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	_, err = model.Query[models.PushSubscription]().
		WhereEq("user_id", user.ID).WhereEq("endpoint", form.Endpoint).Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := models.DeclinePush(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
