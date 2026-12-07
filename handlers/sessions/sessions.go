package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
)

type Login struct {
	Username string `json:"username" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required.Message("El campo es obligatorio.")),
		rule.Field(&f.Password, rule.Required.Message("El campo es obligatorio.")),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Username) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Invalid("username", "Demasiados intentos. Espera un minuto.")
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Username, form.Password, false); err != nil {
		if _, ok := errors.AsType[*web.InputError](err); !ok {
			return web.Fail(err)
		}

		_ = rate.Hit(r, key, limit)
		if err := event.Dispatch(r, events.LoginFallido{Username: form.Username, IP: r.IP()}); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("username", "Usuario o contraseña incorrectos.")
	}

	_ = rate.Clear(r, key)

	return auth.RedirectIntended("/alumnos")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/login")
}
