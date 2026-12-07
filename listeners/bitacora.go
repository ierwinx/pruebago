package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// RegistrarEnBitacora writes one security event to the audit log on the queue.
type RegistrarEnBitacora struct {
	events.Entrada
}

func QueueBitacora(e events.Auditable) RegistrarEnBitacora {
	return RegistrarEnBitacora{e.Entrada()}
}

func (j RegistrarEnBitacora) Handle(ctx context.Context) error {
	entrada := models.Bitacora{UserID: j.UserID, Accion: j.Accion, Detalle: j.Detalle, IP: &j.IP}

	return model.Create(ctx, &entrada)
}
