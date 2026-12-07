package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSeguridadTables(ctx context.Context) error {
	if _, err := db.Exec(ctx, "update users set rol = 'docente' where rol = 'consulta'"); err != nil {
		return err
	}

	err := schema.Create(ctx, "asignaciones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.SmallInteger("grado")
		table.Char("grupo").Length(1)
		table.Timestamps()

		table.Unique("user_id", "grado", "grupo")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "bitacora", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("accion").Length(40)
		table.String("detalle")
		table.String("ip").Length(45).Nullable()
		table.Timestamps()

		table.Index("created_at")
	})
}
