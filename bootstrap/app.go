package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"

	"honeydew/commands"
	"honeydew/database/migrations"
	"honeydew/mails"
	"honeydew/middleware"
	"honeydew/models"
	"honeydew/resources"
	"honeydew/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Filesystems.Disks[models.PapersDisk] = config.LocalDisk{Root: "storage/app/papers"}
		},
		Routes: laravel.Routes{
			Web:    routes.Web,
			Bare:   routes.Bare,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(middleware.House{})
			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Commands:   commands.All,
		Schedule:   commands.Schedule,
		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", mails.SMTP{
				Host:     app.Env().String("MAIL_HOST", ""),
				Port:     app.Env().String("MAIL_PORT", "587"),
				Username: app.Env().String("MAIL_USERNAME", ""),
				Password: app.Env().String("MAIL_PASSWORD", ""),
			})

			return nil
		},
		Packages: []laravel.Package{trustedProxies{}},
	}
}

// trustedProxies trusts the X-Forwarded-* headers of the proxies TRUSTED_PROXIES lists, as
// comma-separated addresses or networks, so links come out as https behind a TLS proxy.
type trustedProxies struct{}

func (trustedProxies) Register(app *laravel.Registrar) error {
	var proxies []string
	for proxy := range strings.SplitSeq(app.Env().String("TRUSTED_PROXIES", ""), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}

	if len(proxies) > 0 {
		app.Middleware(func(m *laravel.Middleware) { m.Proxies = proxies })
	}

	return nil
}
