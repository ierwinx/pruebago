package dispositivos

import (
	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type CerrarSesiones struct {
	Password string `json:"password"`
}

func (CerrarSesiones) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *CerrarSesiones) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password,
			rule.Required.Message("Escribe tu contraseña para confirmar."),
			auth.CurrentPassword.Message("La contraseña no es correcta."),
		),
	)
}

// Destroy signs the user out everywhere except this device...
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[CerrarSesiones]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.SesionesCerradas{UserID: models.CurrentUser(r).ID, IP: r.IP()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Se cerraron tus sesiones en otros dispositivos.")

	return web.Back()
}
