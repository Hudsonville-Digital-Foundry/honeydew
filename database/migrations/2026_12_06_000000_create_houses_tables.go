package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHousesTables(ctx context.Context) error {
	err := schema.Create(ctx, "houses", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("address").Nullable()
		table.Integer("year_built").Nullable()
		table.Date("moved_in_on").Nullable()
		table.String("timezone")
		table.String("calendar_token").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password")
		table.RememberToken()
		table.Boolean("owner")
		table.ForeignID("house_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("token_hash").Unique()
		table.Timestamp("expires_at")
		table.Timestamps()
	})
}
