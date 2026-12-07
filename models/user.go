package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Rol string

const (
	Editor  Rol = "editor"
	Docente Rol = "docente"
)

func (r Rol) Label() string {
	if r == Editor {
		return "Dirección"
	}

	return "Docente"
}

type User struct {
	ID            int64   `json:"id"`
	Username      string  `json:"username"`
	Rol           Rol     `json:"rol"`
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
	// APIToken is the SHA-256 of the API token; the token itself is shown once and never stored.
	APIToken  *string   `json:"-" db:"api_token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Persona      *Persona     `json:"persona,omitzero" model:"has_one"`
	Asignaciones []Asignacion `json:"asignaciones,omitzero" model:"has_many"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
