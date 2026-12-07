package seeders

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

// The data is deterministic so the Go, Rust and Django apps show the same rows.
var (
	nombres   = []string{"Sofía", "Mateo", "Valentina", "Santiago", "Regina", "Sebastián", "Camila", "Leonardo", "Renata", "Diego", "Ximena", "Emiliano"}
	apellidos = []string{"García", "Hernández", "López", "Martínez", "González", "Pérez", "Rodríguez", "Sánchez", "Ramírez", "Cruz", "Flores", "Gómez"}
)

func database(ctx context.Context) error {
	if err := users(ctx); err != nil {
		return err
	}

	return alumnos(ctx)
}

func users(ctx context.Context) error {
	cuentas := []struct {
		username, password string
		rol                models.Rol
		persona            models.Persona
		grupos             []models.Asignacion
	}{
		{"admin", "Admin123!", models.Editor, models.Persona{Nombre: "Ana", Apellidos: "Martínez López", Email: "ana@escuela.test", Puesto: "Directora"}, nil},
		{"docente", "Docente123!", models.Docente, models.Persona{Nombre: "Carlos", Apellidos: "Ramírez Soto", Email: "carlos@escuela.test", Puesto: "Docente"},
			[]models.Asignacion{{Grado: 1, Grupo: "A"}, {Grado: 2, Grupo: "B"}, {Grado: 3, Grupo: "C"}}},
		{"docente2", "Docente123!", models.Docente, models.Persona{Nombre: "Laura", Apellidos: "Méndez Ruiz", Email: "laura@escuela.test", Puesto: "Docente"},
			[]models.Asignacion{{Grado: 4, Grupo: "A"}, {Grado: 5, Grupo: "B"}, {Grado: 6, Grupo: "C"}}},
	}

	for _, cuenta := range cuentas {
		password, err := hash.Make(ctx, cuenta.password)
		if err != nil {
			return err
		}

		user := models.User{Username: cuenta.username, Rol: cuenta.rol, Password: password}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		persona := cuenta.persona
		persona.UserID = user.ID
		if err := model.Create(ctx, &persona); err != nil {
			return err
		}

		for _, asignacion := range cuenta.grupos {
			asignacion.UserID = user.ID
			if err := model.Create(ctx, &asignacion); err != nil {
				return err
			}
		}
	}

	return nil
}

func alumnos(ctx context.Context) error {
	for i := range 24 {
		grado := i%6 + 1
		alumno := models.Alumno{
			Matricula:       fmt.Sprintf("A-%d", 2026001+i),
			Nombre:          nombres[i%12],
			Apellidos:       apellidos[(i*5)%12] + " " + apellidos[(i*7+3)%12],
			Grado:           grado,
			Grupo:           string("ABC"[i%3]),
			FechaNacimiento: date.Date{Year: 2020 - grado, Month: time.Month(i%12 + 1), Day: i%27 + 1},
		}
		if err := model.Create(ctx, &alumno); err != nil {
			return err
		}

		if i%11 == 10 {
			continue
		}

		if err := calificaciones(ctx, alumno.ID, i); err != nil {
			return err
		}
	}

	return nil
}

func calificaciones(ctx context.Context, alumnoID int64, i int) error {
	for j, materia := range models.Materias[:3] {
		calificacion := models.Calificacion{AlumnoID: alumnoID, Materia: materia, Periodo: 1}

		if (i+j)%5 != 0 {
			fecha := date.Date{Year: 2026, Month: time.November, Day: 10 + j}
			nota := numeric.New(int64(60+(i*7+j*13)%41), 1)
			calificacion.PresentoExamen = true
			calificacion.FechaExamen = &fecha
			calificacion.Calificacion = &nota
		}

		if err := model.Create(ctx, &calificacion); err != nil {
			return err
		}
	}

	return nil
}
