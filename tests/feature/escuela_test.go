package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func signIn(client *laraveltest.Client, states ...func(*factory.Faker, *models.User)) *laraveltest.Client {
	user := client.Create(factories.User.State(states...))
	client.Create(factory.New(func(*factory.Faker) models.Persona {
		return models.Persona{UserID: user.ID, Nombre: "Ana", Apellidos: "Ruiz", Email: user.Username, Puesto: "Docente"}
	}))

	return client.ActingAs(&user)
}

func TestGuestsAreSentToLogin(t *testing.T) {
	tests.New(t).Get("/alumnos").AssertRedirect("/login")
}

func TestUsersLogInWithTheirUsername(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"username": {user.Username}, "password": {"password"}}).
		AssertRedirect("/alumnos").
		AssertAuthenticatedAs(&user)

	client.NewBrowser().Post("/login", url.Values{"username": {user.Username}, "password": {"mala"}}).
		AssertGuest()
}

func TestReadOnlyUsersCannotChangeAnything(t *testing.T) {
	client := tests.New(t)
	alumno := client.Create(factories.Alumno)
	viewer := signIn(client)
	path := "/alumnos/" + strconv.FormatInt(alumno.ID, 10)

	viewer.Get("/alumnos").AssertOK().AssertInertia("Alumnos/Index")
	viewer.Get(path).AssertOK().AssertInertia("Alumnos/Show")
	viewer.Get("/alumnos/create").AssertStatus(403)
	viewer.Get(path + "/edit").AssertStatus(403)
	viewer.Post("/alumnos", url.Values{}).AssertStatus(403)
	viewer.Delete(path).AssertStatus(403)

	client.AssertDatabaseHas("alumnos", db.Values{"id": alumno.ID})
}

func TestEditorsManageStudentsAndGrades(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)

	form := url.Values{
		"matricula": {"t-1"}, "nombre": {"Luis"}, "apellidos": {"Mora"},
		"grado": {"2"}, "grupo": {"B"}, "fecha_nacimiento": {"2018-04-01"},
	}
	editor.Post("/alumnos", form).AssertStatus(200)
	client.AssertDatabaseHas("alumnos", db.Values{"matricula": "T-1", "grado": 2})

	alumno := client.Create(factories.Alumno)
	path := "/alumnos/" + strconv.FormatInt(alumno.ID, 10)

	form.Set("matricula", "T-2")
	editor.Put(path, form)
	client.AssertDatabaseHas("alumnos", db.Values{"id": alumno.ID, "matricula": "T-2"})

	grade := url.Values{
		"materia": {"Historia"}, "periodo": {"1"}, "presento_examen": {"1"},
		"fecha_examen": {"2026-11-10"}, "calificacion": {"8.5"},
	}
	editor.Post(path+"/calificaciones", grade)
	client.AssertDatabaseHas("calificaciones", db.Values{"alumno_id": alumno.ID, "materia": "Historia"})

	editor.Post(path+"/calificaciones", grade)
	client.AssertDatabaseCount("calificaciones", 1)

	editor.Delete(path)
	client.AssertDatabaseMissing("alumnos", db.Values{"id": alumno.ID})
	client.AssertDatabaseCount("calificaciones", 0)
}

func TestExamFieldsDependOnWhetherItWasTaken(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)
	alumno := client.Create(factories.Alumno)

	editor.Post("/alumnos/"+strconv.FormatInt(alumno.ID, 10)+"/calificaciones", url.Values{
		"materia": {"Historia"}, "periodo": {"1"}, "presento_examen": {"0"}, "calificacion": {"9"},
	})

	client.AssertDatabaseCount("calificaciones", 0)
}
