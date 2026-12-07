package alumnos

import (
	"time"

	"net/url"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Filtros struct {
	Buscar *string `json:"buscar"`
	Grado  *int    `json:"grado"`
	Examen *string `json:"examen"`
}

func (f *Filtros) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Grado, rule.Between(1, 6)),
		rule.Field(&f.Examen, rule.In("pendiente", "al_dia")),
	)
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

	user := models.CurrentUser(r)
	query := model.Query[models.Alumno]().Scope(models.ConResumen).Scope(models.VisiblesPara(user))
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

	totales, err := totals(r, user)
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

	return inertia.Render("Alumnos/Form", inertia.Props{"alumno": nil, "observaciones": nil})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AlumnoForm]()
	if err != nil {
		return web.Fail(err)
	}

	var alumno models.Alumno
	form.fill(&alumno)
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

	boleta, err := urls.TemporarySignedRoute(r, "boletas.show", 7*24*time.Hour, "alumno", alumno.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Alumnos/Show", inertia.Props{
		"alumno":         alumno,
		"calificaciones": calificaciones,
		"observaciones":  alumno.Notas(),
		"boleta":         boleta,
	})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageAlumnos()); err != nil {
		return web.Fail(err)
	}

	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Alumnos/Form", inertia.Props{"alumno": alumno, "observaciones": alumno.Notas()})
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

	form.fill(&alumno)
	if err := model.Save(r, &alumno); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Alumno actualizado.")

	return web.RedirectRoute("alumnos.show", "alumno", &alumno)
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[ConfirmarPassword](); err != nil {
		return web.Fail(err)
	}

	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &alumno); err != nil {
		return web.Fail(err)
	}

	err = event.Dispatch(r, events.AlumnoEliminado{UserID: models.CurrentUser(r).ID, Matricula: alumno.Matricula, IP: r.IP()})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Alumno eliminado.")

	return web.RedirectRoute("alumnos.index")
}

// totals counts only the students the user may see, so a teacher never learns about other groups.
func totals(r *web.Request, user *models.User) (resumen, error) {
	var totales resumen
	var err error

	visibles := model.Query[models.Alumno]().Scope(models.VisiblesPara(user))
	calificaciones := func() *model.Builder[models.Calificacion] {
		return model.Query[models.Calificacion]().WhereIn("alumno_id", model.Query[models.Alumno]().Scope(models.VisiblesPara(user)).Select("id"))
	}

	if totales.Alumnos, err = visibles.Count(r); err != nil {
		return totales, err
	}
	if totales.Pendientes, err = calificaciones().WhereEq("presento_examen", false).Count(r); err != nil {
		return totales, err
	}

	totales.Promedio, err = calificaciones().Avg[*float64](r, "calificacion")

	return totales, err
}
