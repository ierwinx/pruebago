package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

var Materias = []string{"Matemáticas", "Español", "Ciencias Naturales", "Historia", "Inglés"}

type Calificacion struct {
	ID             int64            `json:"id"`
	AlumnoID       int64            `json:"alumno_id"`
	Materia        string           `json:"materia"`
	Periodo        int              `json:"periodo"`
	PresentoExamen bool             `json:"presento_examen"`
	FechaExamen    *date.Date       `json:"fecha_examen"`
	Calificacion   *numeric.Decimal `json:"calificacion"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

func (Calificacion) TableName() string {
	return "calificaciones"
}

func (Calificacion) Presentados(q *model.Builder[Calificacion]) *model.Builder[Calificacion] {
	return q.WhereEq("presento_examen", true)
}
