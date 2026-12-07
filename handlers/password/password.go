package password

import (
	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (UpdatePassword) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *UpdatePassword) Rules() validation.Rules {
	required := rule.Required.Message("El campo es obligatorio.")

	return validation.For(f,
		rule.Field(&f.CurrentPassword, required, auth.CurrentPassword.Message("La contraseña actual no es correcta.")),
		rule.Field(&f.Password,
			required,
			rule.Password.Message("Usa al menos 8 caracteres, con mayúsculas, minúsculas y números."),
			hash.Password,
			rule.Confirmed.Message("Las contraseñas no coinciden."),
		),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PasswordCambiado{UserID: models.CurrentUser(r).ID, IP: r.IP()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Contraseña actualizada. Se cerraron tus otras sesiones.")

	return web.Back()
}
