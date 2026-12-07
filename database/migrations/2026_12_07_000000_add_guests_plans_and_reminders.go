package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGuestsPlansAndReminders(ctx context.Context) error {
	err := schema.Alter(ctx, "upkeeps", func(table *schema.Blueprint) {
		table.Integer("from_month").Nullable()
		table.Integer("to_month").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "house_jobs", func(table *schema.Blueprint) {
		table.JSON("tags").Default("[]")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("remind").Default("daily")
		table.Boolean("remind_by_email").Default(false)
		table.Date("reminded_on").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "push_keys", func(table *schema.Blueprint) {
		table.ID()
		table.String("public")
		table.String("private")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("endpoint").Unique()
		table.String("p256dh")
		table.String("auth")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "guests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("house_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token").Unique()
		table.Text("welcome").Nullable()
		table.JSON("place_ids")
		table.JSON("person_ids")
		table.Boolean("whole_house")
		table.Boolean("history")
		table.Boolean("can_report")
		table.Date("expires_on").Nullable()
		table.Timestamp("seen_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("house_id").Constrained().CascadeOnDelete()
		link(table, "place_id", "places")
		link(table, "job_id", "house_jobs")
		table.String("name")
		table.JSON("items")
		link(table, "backdrop_id", "papers")
		table.Double("backdrop_width")
		table.Integer("version")
		table.Timestamps()
	})
}
