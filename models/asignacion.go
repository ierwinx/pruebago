package models

import "time"

// Asignacion is a group (grade and section) that a teacher teaches.
type Asignacion struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Grado     int       `json:"grado"`
	Grupo     string    `json:"grupo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Asignacion) TableName() string {
	return "asignaciones"
}
