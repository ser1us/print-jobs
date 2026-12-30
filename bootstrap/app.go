package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	applang "go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/lang"
	"app/listeners"
	"app/locales"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if cfg.App.Env == config.Production {
				// Only the Tailscale container can reach the app there.
				m.TrustedProxies = []string{"*"}
				m.TrustedHeaders = []string{"X-Forwarded-For", "X-Forwarded-Proto"}
			}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(web.MiddlewareFunc(locales.Choose))

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views:        resources.Views,
		Translations: lang.Files,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)
	admin := models.IsAdmin(r, user)
	var pending int
	if admin {
		waiting, err := model.Query[models.User]().WhereEq("access", models.AccessPending).Get(r)
		if err != nil {
			return nil, err
		}
		for _, person := range waiting {
			if !models.IsAdmin(r, &person) {
				pending++
			}
		}
	}

	unread := 0
	if models.HasAccess(r, user) {
		var err error
		if unread, err = models.UnreadComments(r, user).Count(r); err != nil {
			return nil, err
		}
	}

	return inertia.Props{
		"auth.unread":  unread,
		"auth.user":    user,
		"auth.admin":   admin,
		"auth.pending": pending,
		"locale":       applang.Locale(r),
		"name":         config.From(r).App.Name,
		"status":       r.Session().Get("status"),
	}, nil
}
