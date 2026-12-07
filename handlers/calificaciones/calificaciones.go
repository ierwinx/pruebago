package calificaciones

import (
	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.GradeAlumno(&alumno)); err != nil {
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

	calificacion := models.Calificacion{AlumnoID: alumno.ID}
	input.fill(&calificacion)
	if err := model.Create(r, &calificacion); err != nil {
		return web.Fail(err)
	}

	if err := cambio(r, calificacion, events.Registrada); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Calificación registrada.")

	return web.RedirectRoute("alumnos.show", "alumno", &alumno)
}

func Edit(r *web.Request) *web.Response {
	alumno, err := alumnoDe(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.GradeAlumno(&alumno)); err != nil {
		return web.Fail(err)
	}

	calificacion, err := model.FromRoute[models.Calificacion](r, "calificacion")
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

	input.fill(&calificacion)
	if err := model.Save(r, &calificacion); err != nil {
		return web.Fail(err)
	}

	if err := cambio(r, calificacion, events.Actualizada); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Calificación actualizada.")

	return web.RedirectRoute("alumnos.show", "alumno", calificacion.AlumnoID)
}

func Destroy(r *web.Request) *web.Response {
	alumno, err := alumnoDe(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.GradeAlumno(&alumno)); err != nil {
		return web.Fail(err)
	}

	calificacion, err := model.FromRoute[models.Calificacion](r, "calificacion")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &calificacion); err != nil {
		return web.Fail(err)
	}

	if err := cambio(r, calificacion, events.Eliminada); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Calificación eliminada.")

	return web.RedirectRoute("alumnos.show", "alumno", &alumno)
}

func form(alumno models.Alumno, calificacion *models.Calificacion) *web.Response {
	return inertia.Render("Calificaciones/Form", inertia.Props{
		"alumno":       alumno,
		"calificacion": calificacion,
		"materias":     models.Materias,
	})
}

// alumnoDe finds the student a grade belongs to, from the route that names either of them.
func alumnoDe(r *web.Request) (models.Alumno, error) {
	if r.PathValue("calificacion") == "" {
		return model.FromRoute[models.Alumno](r, "alumno")
	}

	calificacion, err := model.FromRoute[models.Calificacion](r, "calificacion")
	if err != nil {
		return models.Alumno{}, err
	}

	return model.Find[models.Alumno](r, calificacion.AlumnoID)
}

func cambio(r *web.Request, calificacion models.Calificacion, tipo events.Cambio) error {
	return event.Dispatch(r, events.CalificacionCambiada{
		UserID:   models.CurrentUser(r).ID,
		AlumnoID: calificacion.AlumnoID,
		Materia:  calificacion.Materia,
		Periodo:  calificacion.Periodo,
		Cambio:   tipo,
		IP:       r.IP(),
	})
}
