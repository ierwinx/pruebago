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
	user := usuario(client, states...)

	return client.ActingAs(&user)
}

// usuario creates a user with the persona the pages greet them by.
func usuario(client *laraveltest.Client, states ...func(*factory.Faker, *models.User)) models.User {
	user := client.Create(factories.User.State(states...))
	client.Create(factory.New(func(*factory.Faker) models.Persona {
		return models.Persona{UserID: user.ID, Nombre: "Ana", Apellidos: "Ruiz", Email: user.Username, Puesto: "Docente"}
	}))

	return user
}

// docenteDe signs in a teacher assigned to the student's group.
func docenteDe(client *laraveltest.Client, alumno models.Alumno) *laraveltest.Client {
	user := usuario(client)
	client.Create(factory.New(func(*factory.Faker) models.Asignacion {
		return models.Asignacion{UserID: user.ID, Grado: alumno.Grado, Grupo: alumno.Grupo}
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

func TestTeachersCannotManageStudents(t *testing.T) {
	client := tests.New(t)
	alumno := client.Create(factories.Alumno)
	docente := docenteDe(client, alumno)
	path := "/alumnos/" + strconv.FormatInt(alumno.ID, 10)

	docente.Get("/alumnos").AssertOK().AssertInertia("Alumnos/Index")
	docente.Get(path).AssertOK().AssertInertia("Alumnos/Show")
	docente.Get("/alumnos/create").AssertStatus(403)
	docente.Get(path + "/edit").AssertStatus(403)
	docente.Post("/alumnos", url.Values{}).AssertStatus(403)
	docente.DeleteJSON(path, map[string]any{"password": "password"}).AssertStatus(403)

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

	editor.DeleteJSON(path, map[string]any{"password": "password"})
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

func TestGradesAreUniquePerSubjectAndPeriod(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)
	alumno := client.Create(factories.Alumno)
	historia := client.Create(factory.New(func(*factory.Faker) models.Calificacion {
		return models.Calificacion{AlumnoID: alumno.ID, Materia: "Historia", Periodo: 1}
	}))
	client.Create(factory.New(func(*factory.Faker) models.Calificacion {
		return models.Calificacion{AlumnoID: alumno.ID, Materia: "Inglés", Periodo: 1}
	}))
	path := "/calificaciones/" + strconv.FormatInt(historia.ID, 10)

	editor.Put(path, url.Values{"materia": {"Inglés"}, "periodo": {"1"}, "presento_examen": {"0"}}).
		AssertInvalid("materia")
	editor.Put(path, url.Values{"materia": {"Historia"}, "periodo": {"2"}, "presento_examen": {"0"}}).
		AssertRedirect("/alumnos/" + strconv.FormatInt(alumno.ID, 10))
	editor.Post("/alumnos/"+strconv.FormatInt(alumno.ID, 10)+"/calificaciones", url.Values{
		"materia": {"Química"}, "periodo": {"1"}, "presento_examen": {"0"},
	}).AssertInvalid("materia")

	client.AssertDatabaseHas("calificaciones", db.Values{"id": historia.ID, "periodo": 2})
	client.AssertDatabaseCount("calificaciones", 2)
}

func TestInvalidFiltersAreIgnored(t *testing.T) {
	client := tests.New(t)
	viewer := signIn(client)

	viewer.Get("/alumnos?examen=borrado&grado=99").AssertOK().AssertInertia("Alumnos/Index")
}
