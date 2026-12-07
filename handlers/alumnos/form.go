package alumnos

import (
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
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
	Observaciones   string    `json:"observaciones"`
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
		rule.Field(&f.Observaciones, rule.Max(2000).Message("Usa como máximo 2000 caracteres.")),
	), nil
}

func (f AlumnoForm) fill(alumno *models.Alumno) {
	alumno.Matricula = f.Matricula
	alumno.Nombre = f.Nombre
	alumno.Apellidos = f.Apellidos
	alumno.Grado = f.Grado
	alumno.Grupo = f.Grupo
	alumno.FechaNacimiento = f.FechaNacimiento
	alumno.Observaciones = nil
	if f.Observaciones != "" {
		alumno.Observaciones = new(crypt.NewEncrypted(f.Observaciones))
	}
}

// ConfirmarPassword asks for the password again before deleting a student and their grades.
type ConfirmarPassword struct {
	Password string `json:"password"`
}

func (ConfirmarPassword) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageAlumnos())
}

func (f *ConfirmarPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password,
			rule.Required.Message("Escribe tu contraseña para confirmar."),
			auth.CurrentPassword.Message("La contraseña no es correcta."),
		),
	)
}
