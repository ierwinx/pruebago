package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Bitacora struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	Accion    string    `json:"accion"`
	Detalle   string    `json:"detalle"`
	IP        *string   `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Bitacora) TableName() string {
	return "bitacora"
}

func ViewBitacora() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Rol == Editor)
	}
}
