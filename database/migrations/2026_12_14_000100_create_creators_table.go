package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCreatorsTable(ctx context.Context) error {
	err := schema.Create(ctx, "creators", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name").Index()
		table.Text("disambiguation").Nullable()
		table.Text("details").Nullable()
		table.String("gender").Length(20).Nullable()
		table.Date("birthdate").Nullable()
		table.String("country").Length(64).Nullable()
		table.Boolean("favorite").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "creator_aliases", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("creator_id").Constrained().CascadeOnDelete()
		table.Text("alias")

		table.Unique("creator_id", "alias")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "creator_links", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("creator_id").Constrained().CascadeOnDelete()
		table.Text("url")

		table.Unique("creator_id", "url")
	})
}
