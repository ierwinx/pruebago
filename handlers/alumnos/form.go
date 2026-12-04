package alumnos

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type AlumnoForm struct {
	Matricula       string    `json:"matricula" transform:"uppercase"`
	Nombre          string    `json:"nombre"`
	Apellidos       string    `json:"apellidos"`
	Grado           int       `json:"grado"`
	Grupo           string    `json:"grupo"`
	FechaNacimiento date.Date `json:"fecha_nacimiento"`
}

func (AlumnoForm) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageAlumnos())
}

func (f *AlumnoForm) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Alumno]()
	if r.PathValue("alumno") != "" {
		alumno, err := model.FromRoute[models.Alumno](r, "alumno")
		if err != nil {
			return validation.Rules{}, err
		}
		unique = unique.Ignore(alumno)
	}

	required := rule.Required.Message("El campo es obligatorio.")

	return validation.For(f,
		rule.Field(&f.Matricula, required, rule.Max(20), unique.Message("Esta matrícula ya está registrada.")),
		rule.Field(&f.Nombre, required, rule.Max(80)),
		rule.Field(&f.Apellidos, required, rule.Max(80)),
		rule.Field(&f.Grado, required, rule.Between(1, 6).Message("El grado debe estar entre 1 y 6.")),
		rule.Field(&f.Grupo, required, rule.In("A", "B", "C").Message("El grupo no es válido.")),
		rule.Field(&f.FechaNacimiento, required, rule.BeforeToday.Message("La fecha debe ser anterior a hoy.")),
	), nil
}

func (f AlumnoForm) alumno() models.Alumno {
	return models.Alumno{
		Matricula:       f.Matricula,
		Nombre:          f.Nombre,
		Apellidos:       f.Apellidos,
		Grado:           f.Grado,
		Grupo:           f.Grupo,
		FechaNacimiento: f.FechaNacimiento,
	}
}
