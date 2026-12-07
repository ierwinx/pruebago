package token

import (
	"crypto/rand"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/handlers/apitokens"
	"app/models"
)

type GenerarToken struct {
	Password string `json:"password"`
}

func (GenerarToken) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *GenerarToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password,
			rule.Required.Message("Escribe tu contraseña para confirmar."),
			auth.CurrentPassword.Message("La contraseña no es correcta."),
		),
	)
}

// Store replaces the user's API token; the plain token is flashed once and
// only its hash is kept.
func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[GenerarToken](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	token := rand.Text() + rand.Text()
	if err := model.Update(r, user, db.Values{"api_token": apitokens.Hash(token)}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.TokenApiCambiado{UserID: user.ID, Generado: true, IP: r.IP()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", token)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{"api_token": nil}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.TokenApiCambiado{UserID: user.ID, Generado: false, IP: r.IP()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Token revocado. Las aplicaciones que lo usaban ya no tienen acceso.")

	return web.Back()
}
