package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEscuelaTables(ctx context.Context) error {
	err := schema.Create(ctx, "personas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("nombre").Length(80)
		table.String("apellidos").Length(80)
		table.String("email").Unique()
		table.String("puesto").Length(80)
		table.Timestamps()

		table.Unique("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "alumnos", func(table *schema.Blueprint) {
		table.ID()
		table.String("matricula").Length(20).Unique()
		table.String("nombre").Length(80)
		table.String("apellidos").Length(80)
		table.SmallInteger("grado")
		table.Char("grupo").Length(1)
		table.Date("fecha_nacimiento")
		table.Timestamps()

		table.Index("grado", "grupo")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "calificaciones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("alumno_id").Constrained().CascadeOnDelete()
		table.String("materia").Length(40)
		table.SmallInteger("periodo")
		table.Boolean("presento_examen").Default(false)
		table.Date("fecha_examen").Nullable()
		table.Decimal("calificacion", 4, 1).Nullable()
		table.Timestamps()

		table.Unique("alumno_id", "materia", "periodo")
	})
}
