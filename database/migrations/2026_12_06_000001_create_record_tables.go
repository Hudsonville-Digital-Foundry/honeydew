package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRecordTables(ctx context.Context) error {
	tables := []struct {
		name   string
		define func(*schema.Blueprint)
	}{
		{"places", func(table *schema.Blueprint) {
			table.String("name")
			table.String("floor")
			table.Integer("position")
			table.JSON("facts")
			table.Text("notes").Nullable()
		}},
		{"people", func(table *schema.Blueprint) {
			table.String("name")
			table.String("trade").Nullable()
			table.String("company").Nullable()
			table.String("phone").Nullable()
			table.String("email").Nullable()
			table.Text("notes").Nullable()
		}},
		{"things", func(table *schema.Blueprint) {
			link(table, "place_id", "places")
			table.String("name")
			table.String("maker").Nullable()
			table.String("model").Nullable()
			table.String("serial").Nullable()
			table.Date("installed_on").Nullable()
			table.Date("warranty_until").Nullable()
			table.Date("retired_on").Nullable()
			table.JSON("facts")
			table.Text("notes").Nullable()
		}},
		{"upkeeps", func(table *schema.Blueprint) {
			table.ForeignID("thing_id").Nullable().References("things").CascadeOnDelete()
			link(table, "place_id", "places")
			table.String("name")
			table.Text("how").Nullable()
			table.Integer("every")
			table.String("unit")
			table.Integer("month").Nullable()
			table.Date("due_on").Index()
			table.Date("last_done_on").Nullable()
		}},
		{"house_jobs", func(table *schema.Blueprint) {
			link(table, "thing_id", "things")
			link(table, "place_id", "places")
			link(table, "person_id", "people")
			link(table, "user_id", "users")
			table.String("name")
			table.Text("notes").Nullable()
			table.String("stage").Index()
			table.String("waiting_on").Nullable()
			table.Date("due_on").Nullable()
			table.Date("finished_on").Nullable()
			table.BigInteger("budget_cents").Nullable()
		}},
		{"entries", func(table *schema.Blueprint) {
			table.String("kind")
			table.Date("happened_on").Index()
			table.String("title")
			table.Text("body").Nullable()
			table.BigInteger("cost_cents").Nullable()
			link(table, "thing_id", "things")
			link(table, "place_id", "places")
			link(table, "job_id", "house_jobs")
			link(table, "upkeep_id", "upkeeps")
			table.Date("was_due_on").Nullable()
			link(table, "person_id", "people")
			table.String("recorded_by").Nullable()
		}},
		{"papers", func(table *schema.Blueprint) {
			table.String("name")
			table.String("kind")
			table.String("path")
			table.String("mime")
			table.BigInteger("size")
			link(table, "thing_id", "things")
			link(table, "place_id", "places")
			link(table, "job_id", "house_jobs")
			link(table, "entry_id", "entries")
			link(table, "person_id", "people")
		}},
	}

	for _, t := range tables {
		err := schema.Create(ctx, t.name, func(table *schema.Blueprint) {
			table.ID()
			table.ForeignID("house_id").References("houses").CascadeOnDelete()
			t.define(table)
			table.Timestamps()
			table.Index("house_id")
		})
		if err != nil {
			return err
		}
	}

	return schema.Create(ctx, "job_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("job_id").References("house_jobs").CascadeOnDelete()
		table.String("name")
		table.Boolean("done")
		table.Timestamps()
		table.Index("job_id")
	})
}

// link is an optional key that clears itself when the record it points at is deleted, so history
// outlives the things it's about.
func link(table *schema.Blueprint, column, references string) {
	table.ForeignID(column).Nullable().References(references).NullOnDelete()
}
