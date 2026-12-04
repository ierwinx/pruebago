package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Alumno = factory.New(func(fake *factory.Faker) models.Alumno {
	return models.Alumno{
		Matricula:       fake.Unique().Email()[:8],
		Nombre:          "Ana",
		Apellidos:       "Pérez",
		Grado:           1,
		Grupo:           "A",
		FechaNacimiento: date.Date{Year: 2019, Month: time.March, Day: 5},
	}
})
