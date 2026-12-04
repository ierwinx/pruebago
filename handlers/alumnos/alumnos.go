package alumnos

import (
	"net/url"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filtros struct {
	Buscar *string `json:"buscar"`
	Grado  *int    `json:"grado"`
	Examen *string `json:"examen"`
}

type resumen struct {
	Alumnos    int      `json:"alumnos"`
	Promedio   *float64 `json:"promedio"`
	Pendientes int      `json:"pendientes"`
}

func Index(r *web.Request) *web.Response {
	filtros, err := r.Query[Filtros]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Alumno]().Scope(models.ConResumen)
	params := url.Values{}

	if filtros.Buscar != nil {
		query = query.Scope(models.Buscar(*filtros.Buscar))
		params.Set("buscar", *filtros.Buscar)
	}
	if filtros.Grado != nil {
		query = query.WhereEq("grado", *filtros.Grado)
		params.Set("grado", strconv.Itoa(*filtros.Grado))
	}
	if filtros.Examen != nil {
		switch *filtros.Examen {
		case "pendiente":
			query = query.WhereRelationEq("calificaciones", "presento_examen", false)
		case "al_dia":
			query = query.Has("calificaciones").WhereDoesntHaveRelationEq("calificaciones", "presento_examen", false)
		}
		params.Set("examen", *filtros.Examen)
	}

	alumnos, err := query.OrderBy("apellidos").OrderBy("nombre").OrderBy("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	totales, err := totals(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Alumnos/Index", inertia.Props{
		"alumnos": alumnos.Appends(params),
		"filtros": filtros,
		"resumen": totales,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageAlumnos()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Alumnos/Form", inertia.Props{"alumno": nil})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AlumnoForm]()
	if err != nil {
		return web.Fail(err)
	}

	alumno := form.alumno()
	if err := model.Create(r, &alumno); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Alumno registrado.")

	return web.RedirectRoute("alumnos.show", "alumno", &alumno)
}

func Show(r *web.Request) *web.Response {
	alumno, err := model.Query[models.Alumno]().Scope(models.ConResumen).FromRoute(r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	calificaciones, err := model.Related[models.Calificacion](&alumno, "calificaciones").
		OrderBy("periodo").
		OrderBy("materia").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Alumnos/Show", inertia.Props{"alumno": alumno, "calificaciones": calificaciones})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageAlumnos()); err != nil {
		return web.Fail(err)
	}

	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Alumnos/Form", inertia.Props{"alumno": alumno})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[AlumnoForm]()
	if err != nil {
		return web.Fail(err)
	}

	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	cambios := form.alumno()
	cambios.ID, cambios.CreatedAt = alumno.ID, alumno.CreatedAt
	if err := model.Save(r, &cambios); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Alumno actualizado.")

	return web.RedirectRoute("alumnos.show", "alumno", &cambios)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageAlumnos()); err != nil {
		return web.Fail(err)
	}

	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &alumno); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Alumno eliminado.")

	return web.RedirectRoute("alumnos.index")
}

func totals(r *web.Request) (resumen, error) {
	var totales resumen
	var err error

	if totales.Alumnos, err = model.Query[models.Alumno]().Count(r); err != nil {
		return totales, err
	}
	if totales.Pendientes, err = model.Query[models.Calificacion]().WhereEq("presento_examen", false).Count(r); err != nil {
		return totales, err
	}

	totales.Promedio, err = model.Query[models.Calificacion]().Avg[*float64](r, "calificacion")

	return totales, err
}
