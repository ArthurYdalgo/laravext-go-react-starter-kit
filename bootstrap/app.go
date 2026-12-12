package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inspiring"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"github.com/arthurydalgo/laravext-go"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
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
		Packages: []laravel.Package{resources.Laravext},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// The frontend sets these cookies with JavaScript, so they're read as they are.
			m.Replace(middleware.EncryptCookies{Except: []string{"appearance", "sidebar"}})

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(laravext.Middleware{Share: share})
			m.Web.Append(theme{})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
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

func share(r *web.Request) (laravext.Props, error) {
	message, author := quote()

	return laravext.Props{
		"name":  config.From(r).App.Name,
		"quote": map[string]string{"message": message, "author": author},
		"auth": map[string]any{
			"user": models.CurrentUser(r),
		},
		"ziggy":      routes.Ziggy(r),
		"appearence": cookie(r, "appearance", "light"),
		"sidebar":    cookie(r, "sidebar", "true"),
	}, nil
}

func quote() (message, author string) {
	quote := inspiring.Quote()
	if i := strings.LastIndex(quote, " - "); i >= 0 {
		return strings.TrimSpace(quote[:i]), strings.TrimSpace(quote[i+3:])
	}

	return quote, ""
}

func cookie(r *web.Request, name, fallback string) string {
	if c, err := r.Cookie(name); err == nil {
		return c.Value
	}

	return fallback
}

// theme gives the root view the appearance, so a full page load renders in
// the visitor's theme before the scripts run.
type theme struct{}

func (theme) Handle(r *web.Request, next web.Next) *web.Response {
	laravext.ViewData(r, "appearance", cookie(r, "appearance", "dark"))

	return next(r)
}
