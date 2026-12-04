package calificaciones

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageAlumnos()); err != nil {
		return web.Fail(err)
	}

	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	return form(alumno, nil)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[CalificacionForm]()
	if err != nil {
		return web.Fail(err)
	}

	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	calificacion := models.Calificacion{
		AlumnoID:       alumno.ID,
		Materia:        input.Materia,
		Periodo:        input.Periodo,
		PresentoExamen: input.PresentoExamen,
		FechaExamen:    input.FechaExamen,
		Calificacion:   input.Calificacion,
	}
	if err := model.Create(r, &calificacion); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Calificación registrada.")

	return web.RedirectRoute("alumnos.show", "alumno", &alumno)
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageAlumnos()); err != nil {
		return web.Fail(err)
	}

	calificacion, err := model.FromRoute[models.Calificacion](r, "calificacion")
	if err != nil {
		return web.Fail(err)
	}

	alumno, err := model.Find[models.Alumno](r, calificacion.AlumnoID)
	if err != nil {
		return web.Fail(err)
	}

	return form(alumno, &calificacion)
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[CalificacionForm]()
	if err != nil {
		return web.Fail(err)
	}

	calificacion, err := model.FromRoute[models.Calificacion](r, "calificacion")
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &calificacion, db.Values{
		"materia":         input.Materia,
		"periodo":         input.Periodo,
		"presento_examen": input.PresentoExamen,
		"fecha_examen":    input.FechaExamen,
		"calificacion":    input.Calificacion,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Calificación actualizada.")

	return web.RedirectRoute("alumnos.show", "alumno", calificacion.AlumnoID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageAlumnos()); err != nil {
		return web.Fail(err)
	}

	calificacion, err := model.FromRoute[models.Calificacion](r, "calificacion")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &calificacion); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Calificación eliminada.")

	return web.RedirectRoute("alumnos.show", "alumno", calificacion.AlumnoID)
}

func form(alumno models.Alumno, calificacion *models.Calificacion) *web.Response {
	return inertia.Render("Calificaciones/Form", inertia.Props{
		"alumno":       alumno,
		"calificacion": calificacion,
		"materias":     models.Materias,
	})
}
