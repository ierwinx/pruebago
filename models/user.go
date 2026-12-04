package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Rol string

const (
	Editor   Rol = "editor"
	Consulta Rol = "consulta"
)

func (r Rol) Label() string {
	if r == Editor {
		return "Editor"
	}

	return "Solo lectura"
}

type User struct {
	ID            int64     `json:"id"`
	Username      string    `json:"username"`
	Rol           Rol       `json:"rol"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Persona *Persona `json:"persona,omitzero" model:"has_one"`
}

// ManageAlumnos covers creating, editing and deleting students and their grades.
func ManageAlumnos() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Rol == Editor)
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
