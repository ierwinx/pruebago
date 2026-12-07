package boletas

import (
	"fmt"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/pdf"
)

// Show serves the report card behind a temporary signed link, so parents can
// open it without an account.
func Show(r *web.Request) *web.Response {
	alumno, err := model.FromRoute[models.Alumno](r, "alumno")
	if err != nil {
		return web.Fail(err)
	}

	calificaciones, err := model.Related[models.Calificacion](&alumno, "calificaciones").
		OrderBy("periodo").
		OrderBy("materia").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(boleta(alumno, calificaciones).Render())).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", `inline; filename="boleta.pdf"`).
		WithHeader("Cache-Control", "private, no-store").
		WithHeader("Referrer-Policy", "no-referrer")
}

func boleta(alumno models.Alumno, calificaciones []models.Calificacion) *pdf.Document {
	doc := &pdf.Document{}
	doc.Text(50, 740, 18, true, "Boleta de calificaciones").
		Text(50, 720, 10, false, "Control Escolar").
		Text(50, 690, 13, true, alumno.Nombre+" "+alumno.Apellidos).
		Text(50, 672, 10, false, fmt.Sprintf("Matrícula %s · %d° %s", alumno.Matricula, alumno.Grado, alumno.Grupo))

	for _, columna := range []struct {
		x      int
		titulo string
	}{{50, "Materia"}, {250, "Periodo"}, {330, "Examen"}, {450, "Calificación"}} {
		doc.Text(columna.x, 640, 10, true, columna.titulo)
	}
	doc.Line(50, 634, 560)

	y := 618
	for _, calificacion := range calificaciones {
		examen, nota := "Pendiente", "-"
		if calificacion.PresentoExamen {
			examen = "Presentado"
		}
		if calificacion.Calificacion != nil {
			nota = calificacion.Calificacion.String()
		}
		doc.Text(50, y, 10, false, calificacion.Materia).
			Text(250, y, 10, false, strconv.Itoa(calificacion.Periodo)).
			Text(330, y, 10, false, examen).
			Text(450, y, 10, false, nota)
		y -= 18
	}
	if len(calificaciones) == 0 {
		doc.Text(50, y, 10, false, "Sin calificaciones registradas.")
	}

	doc.Text(50, 60, 8, false, "Documento de uso personal. El enlace que lo genera caduca a los 7 días.")

	return doc
}
