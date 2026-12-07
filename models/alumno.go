package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Alumno struct {
	ID              int64     `json:"id"`
	Matricula       string    `json:"matricula"`
	Nombre          string    `json:"nombre"`
	Apellidos       string    `json:"apellidos"`
	Grado           int       `json:"grado"`
	Grupo           string    `json:"grupo"`
	FechaNacimiento date.Date `json:"fecha_nacimiento"`
	// Observaciones holds allergies and conditions: health data, so it is stored encrypted.
	Observaciones *crypt.Encrypted[string] `json:"-"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`

	Calificaciones           []Calificacion `json:"calificaciones,omitzero" model:"has_many"`
	ExamenesPresentados      []Calificacion `json:"examenes_presentados,omitzero" model:"has_many,scope=Presentados"`
	CalificacionesCount      *int           `json:"examenes,omitzero" model:"count"`
	ExamenesPresentadosCount *int           `json:"presentados,omitzero" model:"count"`
	Promedio                 *float64       `json:"promedio" model:"avg=calificaciones.calificacion"`
}

// ManageAlumnos covers creating, editing and deleting students, which is left to the school's management.
func ManageAlumnos() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Rol == Editor)
	}
}

func ViewAlumno(alumno *Alumno) auth.Ability[User] {
	return orEditor(teaches(alumno))
}

func GradeAlumno(alumno *Alumno) auth.Ability[User] {
	return orEditor(teaches(alumno))
}

// VisiblesPara keeps the students a user may see: every student for management, their own groups for teachers.
func VisiblesPara(user *User) func(*model.Builder[Alumno]) *model.Builder[Alumno] {
	return func(q *model.Builder[Alumno]) *model.Builder[Alumno] {
		if user.Rol == Editor {
			return q
		}

		return q.WhereExists(db.Table("asignaciones").
			WhereEq("asignaciones.user_id", user.ID).
			WhereColumn("asignaciones.grado", "=", "alumnos.grado").
			WhereColumn("asignaciones.grupo", "=", "alumnos.grupo"))
	}
}

func orEditor(ability auth.Ability[User]) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.Rol == Editor {
			return nil
		}

		return ability(ctx, user)
	}
}

// teaches lets teachers reach only the students in their own groups; others look like they don't exist...
func teaches(alumno *Alumno) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		assigned, err := model.Query[Asignacion]().
			WhereEq("user_id", user.ID).
			WhereEq("grado", alumno.Grado).
			WhereEq("grupo", alumno.Grupo).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !assigned {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// ConResumen loads the average and exam counts the student pages show.
func ConResumen(q *model.Builder[Alumno]) *model.Builder[Alumno] {
	return q.WithCount("calificaciones", "examenes_presentados").WithAvg("calificaciones", "calificacion")
}

func Buscar(texto string) func(*model.Builder[Alumno]) *model.Builder[Alumno] {
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(texto) + "%"

	return func(q *model.Builder[Alumno]) *model.Builder[Alumno] {
		return q.WhereGroup(func(q *model.Builder[Alumno]) *model.Builder[Alumno] {
			return q.WhereLike("matricula", pattern, false).
				OrWhereLike("nombre", pattern, false).
				OrWhereLike("apellidos", pattern, false)
		})
	}
}

// Notas returns the decrypted medical notes, or nil when there are none.
func (a Alumno) Notas() *string {
	if a.Observaciones == nil {
		return nil
	}

	return &a.Observaciones.Value
}
