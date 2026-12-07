package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/alumnos"
	"app/handlers/bitacora"
	"app/handlers/boletas"
	"app/handlers/calificaciones"
	"app/handlers/cuenta"
	"app/handlers/dispositivos"
	"app/handlers/password"
	"app/handlers/passwordresets"
	"app/handlers/sessions"
	"app/handlers/token"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.Redirect("/alumnos")
	}).Name("home")

	route.Get("/boletas/{alumno}", boletas.Show).
		Name("boletas.show").
		Middleware(middleware.ValidateSignature{})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/forgot-password", passwordresets.Create)
		route.Post("/forgot-password", passwordresets.Store)
		route.Get("/reset-password/{token}", passwordresets.Edit).Name("password.reset")
		route.Post("/reset-password", passwordresets.Update)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)

		route.Singleton("cuenta", routing.Singleton{Show: cuenta.Show})
		route.Singleton("password", routing.Singleton{Update: password.Update})
		route.Singleton("dispositivos", routing.Singleton{Destroy: dispositivos.Destroy})
		route.Singleton("token", routing.Singleton{Store: token.Store, Destroy: token.Destroy})
		route.Resource("bitacora", routing.Resource{Index: bitacora.Index})

		route.Resource("alumnos", routing.Resource{
			Index:   alumnos.Index,
			Create:  alumnos.Create,
			Store:   alumnos.Store,
			Show:    alumnos.Show,
			Edit:    alumnos.Edit,
			Update:  alumnos.Update,
			Destroy: alumnos.Destroy,
		})

		route.Prefix("/alumnos/{alumno}").Name("alumnos.").Resource("calificaciones", routing.Resource{
			Create: calificaciones.Create,
			Store:  calificaciones.Store,
		})
		route.Resource("calificaciones", routing.Resource{
			Edit:      calificaciones.Edit,
			Update:    calificaciones.Update,
			Destroy:   calificaciones.Destroy,
			Parameter: "calificacion",
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
