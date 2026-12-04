package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/alumnos"
	"app/handlers/calificaciones"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.Redirect("/alumnos")
	}).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)

		route.Resource("alumnos", routing.Resource{
			Index:   alumnos.Index,
			Create:  alumnos.Create,
			Store:   alumnos.Store,
			Show:    alumnos.Show,
			Edit:    alumnos.Edit,
			Update:  alumnos.Update,
			Destroy: alumnos.Destroy,
		})

		route.Get("/alumnos/{alumno}/calificaciones/create", calificaciones.Create)
		route.Post("/alumnos/{alumno}/calificaciones", calificaciones.Store)
		route.Get("/calificaciones/{calificacion}/edit", calificaciones.Edit)
		route.Put("/calificaciones/{calificacion}", calificaciones.Update)
		route.Delete("/calificaciones/{calificacion}", calificaciones.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
