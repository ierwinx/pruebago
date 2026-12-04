package models

import (
	"strings"
	"time"

	"go.laravel.com/date"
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
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Calificaciones           []Calificacion `json:"calificaciones,omitzero" model:"has_many"`
	ExamenesPresentados      []Calificacion `json:"examenes_presentados,omitzero" model:"has_many,scope=Presentados"`
	CalificacionesCount      *int           `json:"examenes,omitzero" model:"count"`
	ExamenesPresentadosCount *int           `json:"presentados,omitzero" model:"count"`
	Promedio                 *float64       `json:"promedio" model:"avg=calificaciones.calificacion"`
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
