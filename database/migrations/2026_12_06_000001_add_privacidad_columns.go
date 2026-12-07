package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPrivacidadColumns(ctx context.Context) error {
	err := schema.Alter(ctx, "alumnos", func(table *schema.Blueprint) {
		table.Text("observaciones").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("api_token").Length(64).Nullable().Unique()
	})
}
