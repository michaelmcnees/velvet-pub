package bootstrap

import (
	"context"
	"net/url"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/actions"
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
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if proxies := trustedProxies(); len(proxies) > 0 {
				m.Proxies = proxies
			}

			if hosts := trustedHosts(cfg.App.URL); len(hosts) > 0 {
				m.Replace(middleware.TrustHosts{Hosts: hosts})
			}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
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

	return inertia.Props{
		"name":                              config.From(r).App.Name,
		"status":                            r.Session().Get("status"),
		"auth.user":                         user,
		"auth.permissions.users.manage":     user != nil && user.IsAdmin(),
		"auth.permissions.libraries.manage": user != nil && user.IsAdmin(),
		"activity": inertia.Lazy(func(ctx context.Context) (*actions.Activity, error) {
			if user == nil {
				return nil, nil
			}
			activity, err := actions.CurrentActivity(ctx)

			return &activity, err
		}),
	}, nil
}

// Extra hosts let services on the internal network, such as Whisparr's webhook, reach Velvet by
// a cluster or LAN address. The APP_URL host stays trusted alongside them.
func trustedHosts(appURL string) []string {
	var hosts []string
	for host := range strings.SplitSeq(os.Getenv("TRUSTED_HOSTS"), ",") {
		if host = strings.TrimSpace(host); host != "" {
			hosts = append(hosts, host)
		}
	}
	if len(hosts) == 0 {
		return nil
	}
	if app, err := url.Parse(appURL); err == nil && app.Hostname() != "" {
		hosts = append(hosts, app.Hostname(), "*."+app.Hostname())
	}

	return hosts
}

// Read straight from the environment because the middleware hook gets no config.Env...
func trustedProxies() []string {
	var proxies []string
	for proxy := range strings.SplitSeq(os.Getenv("TRUSTED_PROXIES"), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}

	return proxies
}
