package bitacora

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewBitacora()); err != nil {
		return web.Fail(err)
	}

	entradas, err := model.Query[models.Bitacora]().With("user").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Bitacora/Index", inertia.Props{"entradas": entradas})
}
