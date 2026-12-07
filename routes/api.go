package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/alumnos"
	"app/handlers/apitokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Get("/alumnos", alumnos.Index)
		route.Get("/alumnos/{alumno}", alumnos.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
