package events

import "fmt"

// Entrada is what the audit log keeps of a security event.
type Entrada struct {
	UserID  *int64
	Accion  string
	Detalle string
	IP      string
}

// Auditable events are written to the audit log.
type Auditable interface {
	Entrada() Entrada
}

type LoginFallido struct {
	Username string
	IP       string
}

func (e LoginFallido) Entrada() Entrada {
	return Entrada{Accion: "login_fallido", Detalle: fmt.Sprintf("Intento con el usuario «%s»", e.Username), IP: e.IP}
}

type PasswordCambiado struct {
	UserID int64
	IP     string
}

func (e PasswordCambiado) Entrada() Entrada {
	return Entrada{UserID: &e.UserID, Accion: "password_cambiado", Detalle: "Cambió su contraseña", IP: e.IP}
}

type PasswordRestablecido struct {
	UserID int64
	IP     string
}

func (e PasswordRestablecido) Entrada() Entrada {
	return Entrada{UserID: &e.UserID, Accion: "password_restablecido", Detalle: "Restableció su contraseña con un enlace", IP: e.IP}
}

type SesionesCerradas struct {
	UserID int64
	IP     string
}

func (e SesionesCerradas) Entrada() Entrada {
	return Entrada{UserID: &e.UserID, Accion: "sesiones_cerradas", Detalle: "Cerró sus sesiones en otros dispositivos", IP: e.IP}
}

type AlumnoEliminado struct {
	UserID    int64
	Matricula string
	IP        string
}

func (e AlumnoEliminado) Entrada() Entrada {
	return Entrada{UserID: &e.UserID, Accion: "alumno_eliminado", Detalle: "Eliminó al alumno " + e.Matricula, IP: e.IP}
}

type Cambio string

const (
	Registrada  Cambio = "registrada"
	Actualizada Cambio = "actualizada"
	Eliminada   Cambio = "eliminada"
)

type CalificacionCambiada struct {
	UserID   int64
	AlumnoID int64
	Materia  string
	Periodo  int
	Cambio   Cambio
	IP       string
}

func (e CalificacionCambiada) Entrada() Entrada {
	detalle := fmt.Sprintf("Calificación de %s (periodo %d) %s para el alumno #%d", e.Materia, e.Periodo, e.Cambio, e.AlumnoID)

	return Entrada{UserID: &e.UserID, Accion: "calificacion_cambiada", Detalle: detalle, IP: e.IP}
}

type TokenApiCambiado struct {
	UserID   int64
	Generado bool
	IP       string
}

func (e TokenApiCambiado) Entrada() Entrada {
	if e.Generado {
		return Entrada{UserID: &e.UserID, Accion: "token_api_generado", Detalle: "Generó un token para la API", IP: e.IP}
	}

	return Entrada{UserID: &e.UserID, Accion: "token_api_revocado", Detalle: "Revocó su token de la API", IP: e.IP}
}
