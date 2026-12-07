package models

import (
	"time"

	"go.laravel.com/mail"
)

type Persona struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Nombre    string    `json:"nombre"`
	Apellidos string    `json:"apellidos"`
	Email     string    `json:"email"`
	Puesto    string    `json:"puesto"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (p Persona) NombreCompleto() string {
	return p.Nombre + " " + p.Apellidos
}

func (p Persona) MailAddress() mail.Address {
	return mail.Address{Name: p.NombreCompleto(), Email: p.Email}
}
