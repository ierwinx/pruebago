package calificaciones

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CalificacionForm struct {
	Materia        string           `json:"materia"`
	Periodo        int              `json:"periodo"`
	PresentoExamen bool             `json:"presento_examen"`
	FechaExamen    *date.Date       `json:"fecha_examen"`
	Calificacion   *numeric.Decimal `json:"calificacion"`
}

func (CalificacionForm) Authorize(r *web.Request) error {
	alumno, err := alumnoDe(r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.GradeAlumno(&alumno))
}

func (f *CalificacionForm) Rules(r *web.Request) (validation.Rules, error) {
	unique, err := uniqueMateria(r, f.Periodo)
	if err != nil {
		return validation.Rules{}, err
	}

	required := rule.Required.Message("El campo es obligatorio.")
	prohibited := rule.Prohibited.Message("Déjalo vacío si no presentó el examen.")

	return validation.For(f,
		rule.Field(&f.Materia,
			required,
			rule.In(models.Materias...).Message("La materia no es válida."),
			unique.Message("Ya existe una calificación de esta materia en el periodo."),
		),
		rule.Field(&f.Periodo, required, rule.Between(1, 3).Message("El periodo debe estar entre 1 y 3.")),
		rule.Field(&f.FechaExamen,
			rule.When(f.PresentoExamen, required, rule.TodayOrBefore.Message("La fecha no puede ser futura.")),
			rule.When(!f.PresentoExamen, prohibited),
		),
		rule.Field(&f.Calificacion,
			rule.When(f.PresentoExamen, required, rule.Between(0, 10).Message("La calificación debe estar entre 0 y 10.")),
			rule.When(!f.PresentoExamen, prohibited),
		),
	), nil
}

func (f CalificacionForm) fill(calificacion *models.Calificacion) {
	calificacion.Materia = f.Materia
	calificacion.Periodo = f.Periodo
	calificacion.PresentoExamen = f.PresentoExamen
	calificacion.FechaExamen = f.FechaExamen
	calificacion.Calificacion = f.Calificacion
}

// uniqueMateria allows one grade per student, subject and period.
func uniqueMateria(r *web.Request, periodo int) (model.UniqueRule[models.Calificacion], error) {
	unique := model.Unique[models.Calificacion]("materia").Where("periodo", periodo)

	if r.PathValue("calificacion") == "" {
		return unique.Where("alumno_id", r.PathValue("alumno")), nil
	}

	calificacion, err := model.FromRoute[models.Calificacion](r, "calificacion")
	if err != nil {
		return unique, err
	}

	return unique.Where("alumno_id", calificacion.AlumnoID).Ignore(calificacion), nil
}
