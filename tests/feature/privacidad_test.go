package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/handlers/apitokens"
	"app/models"
	"app/tests"
)

// 5. Sensitive data...

func TestMedicalNotesAreEncryptedAtRest(t *testing.T) {
	client := tests.New(t)
	editor := signIn(client, factories.Editor)

	editor.Post("/alumnos", url.Values{
		"matricula": {"T-1"}, "nombre": {"Luis"}, "apellidos": {"Mora"}, "grado": {"1"}, "grupo": {"A"},
		"fecha_nacimiento": {"2018-04-01"}, "observaciones": {"Alergia a la penicilina"},
	}).AssertValid()

	alumno, err := model.Query[models.Alumno]().WhereEq("matricula", "T-1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	guardado, err := db.SelectOne[string](client.Context(), "select observaciones from alumnos where id = ?", alumno.ID)
	if err != nil {
		t.Fatal(err)
	}
	if guardado == "" || strings.Contains(guardado, "penicilina") {
		t.Fatalf("expected ciphertext in the database, got %q", guardado)
	}

	editor.Get("/alumnos/" + id(alumno.ID)).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("observaciones", "Alergia a la penicilina").Etc()
	})
	editor.Get("/alumnos").AssertDontSee("penicilina")
}

func TestReportCardsNeedAValidSignature(t *testing.T) {
	client := tests.New(t)
	alumno := client.Create(factories.Alumno, func(a *models.Alumno) {
		a.Nombre = "Luis (Lucho)"
		a.Apellidos = "Mora"
		a.FechaNacimiento = date.Date{Year: 2018, Month: 4, Day: 1}
	})
	otro := client.Create(factories.Alumno)
	calificacionDe(client, alumno, "Historia")
	docente := docenteDe(client, alumno)
	enlace := docente.Get("/alumnos/" + id(alumno.ID)).Prop[string]("boleta")
	enlace = enlace[strings.Index(enlace, "/boletas/"):]

	guest := client.NewBrowser()
	boleta := guest.Get(enlace).
		AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Cache-Control", "private, no-store")
	if !strings.HasPrefix(boleta.Body, "%PDF-") || !strings.HasSuffix(strings.TrimSpace(boleta.Body), "%%EOF") {
		t.Fatal("expected a PDF document")
	}
	if !strings.Contains(boleta.Body, `(Luis \(Lucho\) Mora)`) || !strings.Contains(boleta.Body, "(Historia)") {
		t.Fatal("expected the student's name, escaped, and grades in the PDF")
	}

	guest.Get("/boletas/" + id(alumno.ID)).AssertForbidden()
	guest.Get(strings.Replace(enlace, "/boletas/"+id(alumno.ID), "/boletas/"+id(otro.ID), 1)).AssertForbidden()
	client.Travel(8 * 24 * time.Hour)
	guest.Get(enlace).AssertForbidden()
}

// 6. API with tokens and CORS...

func TestTheAPINeedsAValidToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/alumnos").AssertUnauthorized()
	client.WithToken("inventado").GetJSON("/api/alumnos").AssertUnauthorized()
}

func TestAPITokensAreShownOnceAndStoredHashed(t *testing.T) {
	client := tests.New(t)
	propio := alumnoEn(client, 1, "A")
	ajeno := alumnoEn(client, 4, "B")
	docente := docenteDe(client, propio)

	docente.Post("/token", url.Values{"password": {"mala"}}).AssertInvalid("password")
	cuenta := docente.From("/cuenta").Post("/token", url.Values{"password": {"password"}}).AssertValid()
	token := cuenta.Flash[string]("token")

	user, err := model.Find[models.User](client.Context(), models.CurrentUser(cuenta.Request).ID)
	if err != nil {
		t.Fatal(err)
	}
	docente = client.ActingAs(&user)
	docente.Get("/cuenta").
		AssertFlashMissing("token").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("tiene_token", true).Etc() })
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "api_token": apitokens.Hash(token)})
	client.AssertDatabaseMissing("users", db.Values{"api_token": token})

	api := client.NewBrowser().WithToken(token)
	api.GetJSON("/api/alumnos").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", propio.ID).
		AssertJSONMissingPath("data.0.observaciones")
	api.GetJSON("/api/alumnos/"+id(propio.ID)).AssertOK().AssertJSONPath("alumno.matricula", propio.Matricula)
	api.GetJSON("/api/alumnos/" + id(ajeno.ID)).AssertNotFound()

	docente.Delete("/token").AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "api_token": nil})
	api.GetJSON("/api/alumnos").AssertUnauthorized()
}

func TestOnlyListedOriginsMayCallTheAPI(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://portal.escuela.test")
	client := tests.New(t)

	client.WithHeader("Origin", "https://portal.escuela.test").Get("/api/version").
		AssertHeader("Access-Control-Allow-Origin", "https://portal.escuela.test")
	client.WithHeader("Origin", "https://malicioso.test").Get("/api/version").
		AssertHeaderMissing("Access-Control-Allow-Origin")
}

func TestNoOriginMayCallTheAPIUnlessListed(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Origin", "https://portal.escuela.test").Get("/api/version").
		AssertOK().
		AssertHeaderMissing("Access-Control-Allow-Origin")
}

func TestTheAPIIsRateLimited(t *testing.T) {
	client := tests.New(t)

	for range 60 {
		client.Get("/api/version").AssertOK()
	}
	client.Get("/api/version").AssertTooManyRequests()
}

// 7. Headers...

func TestHSTSIsSentOnlyWhenTheLocalProxySaysHTTPS(t *testing.T) {
	client := tests.New(t)

	client.WithIP("127.0.0.1").WithHeader("X-Forwarded-Proto", "https").Get("/login").
		AssertHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	client.WithIP("203.0.113.7").WithHeader("X-Forwarded-Proto", "https").Get("/login").
		AssertHeaderMissing("Strict-Transport-Security")
}

func TestPagesSendAStrictContentSecurityPolicy(t *testing.T) {
	client := tests.New(t)

	response := client.Get("/login").
		AssertOK().
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeaderPresent("Permissions-Policy").
		AssertHeader("X-Frame-Options", "SAMEORIGIN").
		AssertHeaderMissing("Strict-Transport-Security")

	csp := response.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "'strict-dynamic'") || !strings.Contains(csp, "object-src 'none'") {
		t.Fatalf("unexpected CSP %q", csp)
	}
	_, rest, _ := strings.Cut(csp, "'nonce-")
	nonce, _, _ := strings.Cut(rest, "'")
	response.AssertSeeHTML(`nonce="` + nonce + `"`)

	if client.Get("/login").Header.Get("Content-Security-Policy") == csp {
		t.Fatal("expected a new nonce per request")
	}
}
