package bootstrap

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/security"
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
		Configure: configure,
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// HTTPS ends at a reverse proxy on this same machine (see the README), so
			// its X-Forwarded-* headers are trusted only from loopback.
			m.Proxies = []string{"127.0.0.1", "::1"}
			m.Global.Append(security.Headers{})
			// The read-only API takes bearer tokens, so other origins get GET without
			// cookies, and only the ones listed in CORS_ALLOWED_ORIGINS. The middleware
			// option gets no env, so this reads the process environment, where Laravel
			// copies .env.
			cors := middleware.HandleCORS{
				Paths:          []string{"api/*"},
				AllowedOrigins: origins(os.Getenv("CORS_ALLOWED_ORIGINS")),
				AllowedMethods: []string{"GET"},
				AllowedHeaders: []string{"Authorization", "Accept"},
				MaxAge:         time.Hour,
			}
			if len(cors.AllowedOrigins) == 0 {
				// To HandleCORS no origins means every origin; a pattern that matches
				// nothing closes the API instead.
				cors.AllowedOriginPatterns = []*regexp.Regexp{regexp.MustCompile(`a^`)}
			}
			m.Replace(cors)
			m.API.Append(middleware.ThrottlePerMinute(60))

			m.Web.Append(auth.Session[models.User]{Username: "username"})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views:    resources.Views,
		Password: rule.Password.Min(8).MixedCase().Numbers(),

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

// configure refuses to start in production with debug mode on, since debug
// pages expose internals.
func configure(cfg *config.Config, env *config.Env) {
	if cfg.App.Env == config.Production && cfg.App.Debug {
		env.Value("APP_DEBUG", false, func(string) (bool, error) {
			return false, errors.New("must be false in production: debug pages expose internals")
		})
	}
}

func origins(list string) []string {
	var allowed []string
	for origin := range strings.SplitSeq(list, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowed = append(allowed, origin)
		}
	}

	return allowed
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	if err := model.LoadMissing(r, user, "persona"); err != nil {
		return nil, err
	}

	gestionar, err := auth.Can(r, models.ManageAlumnos())
	if err != nil {
		return nil, err
	}

	bitacora, err := auth.Can(r, models.ViewBitacora())
	if err != nil {
		return nil, err
	}

	props["auth.user"] = map[string]string{"nombre": user.Persona.NombreCompleto(), "rol": user.Rol.Label()}
	props["auth.gestionar"] = gestionar
	props["auth.bitacora"] = bitacora

	return props, nil
}
