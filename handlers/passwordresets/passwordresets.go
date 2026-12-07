package passwordresets

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type SolicitarEnlace struct {
	Username string `json:"username" transform:"lowercase"`
}

func (f *SolicitarEnlace) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Username, rule.Required.Message("El campo es obligatorio.")))
}

type RestablecerPassword struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *RestablecerPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Username, rule.Required),
		rule.Field(&f.Password,
			rule.Required.Message("El campo es obligatorio."),
			rule.Password.Message("Usa al menos 8 caracteres, con mayúsculas, minúsculas y números."),
			hash.Password,
			rule.Confirmed.Message("Las contraseñas no coinciden."),
		),
	)
}

// Enlace reads the reset link's query string, where Laravel puts the login name under "email"...
type Enlace struct {
	Email string `json:"email"`
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword")
}

// Store mails the link to the user's persona, since users sign in with a username rather than an email.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SolicitarEnlace]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, form.Username, func(ctx context.Context, user *models.User, link string) error {
		if err := model.LoadMissing(ctx, user, "persona"); err != nil {
			return err
		}
		if user.Persona == nil {
			return nil
		}

		return mail.To(user.Persona).Queue(ctx, auth.ResetPasswordEmail{URL: link})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Si el usuario existe, enviamos un enlace al correo registrado.")

	return web.Back()
}

func Edit(r *web.Request) *web.Response {
	enlace, err := r.Query[Enlace]()
	if err != nil {
		return web.Fail(err)
	}

	token := r.PathValue("token")
	user, err := auth.ValidateResetToken[models.User](r, enlace.Email, token)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token":   token,
		"usuario": enlace.Email,
		"vigente": user != nil,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[RestablecerPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Username, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PasswordRestablecido{UserID: user.ID, IP: r.IP()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tu contraseña se restableció. Ya puedes iniciar sesión.")

	return web.RedirectRoute("login")
}
