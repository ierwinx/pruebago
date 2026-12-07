package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func alumnoEn(client *laraveltest.Client, grado int, grupo string) models.Alumno {
	return client.Create(factories.Alumno, func(a *models.Alumno) { a.Grado, a.Grupo = grado, grupo })
}

func calificacionDe(client *laraveltest.Client, alumno models.Alumno, materia string) models.Calificacion {
	return client.Create(factory.New(func(*factory.Faker) models.Calificacion {
		return models.Calificacion{AlumnoID: alumno.ID, Materia: materia, Periodo: 1}
	}))
}

func id(n int64) string {
	return strconv.FormatInt(n, 10)
}

// 1. Record-level authorization...

func TestTeachersOnlySeeTheirOwnGroups(t *testing.T) {
	client := tests.New(t)
	propio := alumnoEn(client, 1, "A")
	ajeno := alumnoEn(client, 4, "B")
	docente := docenteDe(client, propio)
	calificacionDe(client, ajeno, "Historia")

	docente.Get("/alumnos").
		AssertInertia("Alumnos/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("alumnos.data", 1).
				Equals("alumnos.data.0.id", propio.ID).
				Equals("resumen.alumnos", 1).
				Equals("resumen.pendientes", 0).
				Etc()
		})
	docente.Get("/alumnos/" + id(ajeno.ID)).AssertNotFound()
}

func TestTeachersOnlyGradeTheirOwnGroups(t *testing.T) {
	client := tests.New(t)
	propio := alumnoEn(client, 1, "A")
	ajeno := alumnoEn(client, 4, "B")
	docente := docenteDe(client, propio)
	notaAjena := calificacionDe(client, ajeno, "Historia")
	grade := url.Values{"materia": {"Inglés"}, "periodo": {"1"}, "presento_examen": {"0"}}

	docente.Post("/alumnos/"+id(propio.ID)+"/calificaciones", grade).AssertRedirect("/alumnos/" + id(propio.ID))
	docente.Get("/alumnos/" + id(ajeno.ID) + "/calificaciones/create").AssertNotFound()
	docente.Post("/alumnos/"+id(ajeno.ID)+"/calificaciones", grade).AssertNotFound()

	path := "/calificaciones/" + id(notaAjena.ID)
	docente.Get(path + "/edit").AssertNotFound()
	docente.Put(path, grade).AssertNotFound()
	docente.Delete(path).AssertNotFound()

	client.AssertDatabaseHas("calificaciones", db.Values{"id": notaAjena.ID, "materia": "Historia"})
	client.AssertDatabaseCount("calificaciones", 2)
}

// 2. Classic attacks against what already exists...

func TestCrossSiteRequestsAreRejected(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)
	alumno := client.Create(factories.Alumno)

	editor.WithHeader("Sec-Fetch-Site", "cross-site").
		DeleteJSON("/alumnos/"+id(alumno.ID), map[string]any{"password": "password"}).
		AssertStatus(419)

	client.AssertDatabaseHas("alumnos", db.Values{"id": alumno.ID})
}

func TestUnexpectedFieldsAreNotMassAssigned(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)
	alumno := client.Create(factories.Alumno)
	otro := client.Create(factories.Alumno)

	editor.Put("/alumnos/"+id(alumno.ID), url.Values{
		"id": {"999999"}, "matricula": {"T-9"}, "nombre": {"Luis"}, "apellidos": {"Mora"},
		"grado": {"2"}, "grupo": {"B"}, "fecha_nacimiento": {"2018-04-01"}, "created_at": {"2000-01-01 00:00:00"},
	}).AssertRedirect("/alumnos/" + id(alumno.ID))
	editor.Post("/alumnos/"+id(alumno.ID)+"/calificaciones", url.Values{
		"alumno_id": {id(otro.ID)}, "materia": {"Historia"}, "periodo": {"1"}, "presento_examen": {"0"},
	}).AssertRedirect("/alumnos/" + id(alumno.ID))

	docente := usuario(client)
	client.ActingAs(&docente).Put("/password", url.Values{
		"current_password": {"password"}, "password": {"Nueva1234"}, "password_confirmation": {"Nueva1234"}, "rol": {"editor"},
	}).AssertValid()

	client.AssertDatabaseHas("alumnos", db.Values{"id": alumno.ID, "matricula": "T-9"})
	client.AssertDatabaseMissing("alumnos", db.Values{"id": 999999})
	client.AssertDatabaseHas("calificaciones", db.Values{"alumno_id": alumno.ID})
	client.AssertDatabaseMissing("calificaciones", db.Values{"alumno_id": otro.ID})
	client.AssertDatabaseHas("users", db.Values{"id": docente.ID, "rol": "docente"})
}

func TestStudentNamesAreEscapedInThePage(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)
	alumno := client.Create(factories.Alumno, func(a *models.Alumno) {
		a.Nombre = "<script>alert(1)</script>"
		a.FechaNacimiento = date.Date{Year: 2018, Month: 4, Day: 1}
	})

	editor.Get("/alumnos/" + id(alumno.ID)).AssertOK().AssertDontSeeHTML("<script>alert(1)</script>")
}

func TestSearchTreatsWildcardsAndQuotesAsText(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)
	client.Create(factories.Alumno)

	for _, buscar := range []string{"%", "_", "' or 1=1 --"} {
		editor.Get("/alumnos?buscar=" + url.QueryEscape(buscar)).
			AssertOK().
			AssertInertiaMatches(func(props *webtest.JSON) { props.Count("alumnos.data", 0).Etc() })
	}
}

// 3. Account lifecycle...

func TestUsersChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := usuario(client)
	acting := client.ActingAs(&user)

	acting.Put("/password", url.Values{
		"current_password": {"mala"}, "password": {"Nueva1234"}, "password_confirmation": {"Nueva1234"},
	}).AssertInvalid("current_password")
	acting.Put("/password", url.Values{
		"current_password": {"password"}, "password": {"debil"}, "password_confirmation": {"debil"},
	}).AssertInvalid("password")
	acting.Put("/password", url.Values{
		"current_password": {"password"}, "password": {"Nueva1234"}, "password_confirmation": {"Nueva1234"},
	}).AssertValid()

	client.NewBrowser().
		Post("/login", url.Values{"username": {user.Username}, "password": {"Nueva1234"}}).
		AssertAuthenticatedAs(&user)
}

func TestUsersLogOutTheirOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := usuario(client)
	dispatched := eventtest.New(client, eventtest.Only(events.SesionesCerradas{}))
	acting := client.ActingAs(&user)

	acting.DeleteJSON("/dispositivos", map[string]any{"password": "mala"}).AssertInvalid("password")
	acting.DeleteJSON("/dispositivos", map[string]any{"password": "password"}).AssertValid().AssertAuthenticatedAs(&user)

	dispatched.AssertDispatchedTimes[events.SesionesCerradas](1)
}

func TestUsersResetAForgottenPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := usuario(client)

	client.Post("/forgot-password", url.Values{"username": {"nadie"}})
	emails.AssertNothingSent()

	client.Post("/forgot-password", url.Values{"username": {user.Username}})

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 || !sent[0].Email.HasTo(user.Username) {
		t.Fatalf("expected one reset email to the persona, got %d", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Post("/reset-password", url.Values{
		"token": {"falso"}, "username": {user.Username}, "password": {"Nueva1234"}, "password_confirmation": {"Nueva1234"},
	}).AssertInvalid("email")
	client.Post("/reset-password", url.Values{
		"token": {token}, "username": {user.Username}, "password": {"Nueva1234"}, "password_confirmation": {"Nueva1234"},
	}).AssertRedirect("/login")
	client.NewBrowser().
		Post("/login", url.Values{"username": {user.Username}, "password": {"Nueva1234"}}).
		AssertAuthenticatedAs(&user)
}

func TestDeletingAStudentAsksForThePassword(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)
	alumno := client.Create(factories.Alumno)
	path := "/alumnos/" + id(alumno.ID)

	editor.DeleteJSON(path, map[string]any{}).AssertInvalid("password")
	editor.DeleteJSON(path, map[string]any{"password": "mala"}).AssertInvalid("password")

	client.AssertDatabaseHas("alumnos", db.Values{"id": alumno.ID})
}

// 4. Audit log...

func TestSecurityEventsAreWrittenToTheAuditLog(t *testing.T) {
	client := tests.New(t)
	editorUser := usuario(client, factories.Editor)
	editor := client.ActingAs(&editorUser)
	alumno := client.Create(factories.Alumno)

	client.NewBrowser().Post("/login", url.Values{"username": {"intruso"}, "password": {"x"}})
	editor.Post("/alumnos/"+id(alumno.ID)+"/calificaciones", url.Values{
		"materia": {"Historia"}, "periodo": {"1"}, "presento_examen": {"0"},
	}).AssertValid()
	editor.DeleteJSON("/alumnos/"+id(alumno.ID), map[string]any{"password": "password"}).AssertValid()

	client.AssertDatabaseHas("bitacora", db.Values{"accion": "login_fallido", "user_id": nil})
	client.AssertDatabaseHas("bitacora", db.Values{"accion": "calificacion_cambiada", "user_id": editorUser.ID})
	client.AssertDatabaseHas("bitacora", db.Values{"accion": "alumno_eliminado", "user_id": editorUser.ID})
}

func TestPasswordChangesAreDispatchedAsEvents(t *testing.T) {
	client := tests.New(t)
	user := usuario(client)
	dispatched := eventtest.New(client, eventtest.Only(events.PasswordCambiado{}, events.AlumnoEliminado{}))

	client.ActingAs(&user).Put("/password", url.Values{
		"current_password": {"password"}, "password": {"Nueva1234"}, "password_confirmation": {"Nueva1234"},
	}).AssertValid()

	dispatched.AssertDispatched(func(e events.PasswordCambiado) bool { return e.UserID == user.ID })
	dispatched.AssertNotDispatched[events.AlumnoEliminado]()
}

func TestOnlyManagementReadsTheAuditLog(t *testing.T) {
	client := tests.New(t)
	docente := signIn(client)

	docente.Get("/bitacora").AssertForbidden()
	signIn(client, factories.Editor).Get("/bitacora").AssertOK().AssertInertia("Bitacora/Index")
}
