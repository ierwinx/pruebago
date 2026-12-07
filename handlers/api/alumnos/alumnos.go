package alumnos

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	alumnos, err := model.Query[models.Alumno]().
		Scope(models.VisiblesPara(models.CurrentUser(r))).
		OrderBy("apellidos").
		OrderBy("id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(alumnos)
}

func Show(r *web.Request) *web.Response {
	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewAlumno(&alumno)); err != nil {
		return web.Fail(err)
	}

	calificaciones, err := model.Related[models.Calificacion](&alumno, "calificaciones").
		OrderBy("periodo").
		OrderBy("materia").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"alumno": alumno, "calificaciones": calificaciones})
}
