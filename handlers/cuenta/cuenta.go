package cuenta

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Cuenta/Show", inertia.Props{"tiene_token": models.CurrentUser(r).APIToken != nil})
}
