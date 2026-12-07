package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConnectionsTables(ctx context.Context) error {
	err := schema.Create(ctx, "mcp_clients", func(table *schema.Blueprint) {
		table.ID()
		table.String("client_id").Unique()
		table.String("name")
		table.JSON("redirect_uris")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "mcp_codes", func(table *schema.Blueprint) {
		table.ID()
		table.String("code_hash").Unique()
		table.String("client_id")
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("redirect_uri")
		table.String("challenge")
		table.Timestamp("expires_at")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "mcp_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("client_id").Nullable()
		table.String("token_hash").Unique()
		table.String("refresh_hash").Nullable().Unique()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("refresh_expires_at").Nullable()
		table.Timestamp("used_at").Nullable()
		table.Timestamps()
	})
}
