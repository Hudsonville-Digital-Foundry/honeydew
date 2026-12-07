package migrations

import (
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/session"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_sessions_table", Run: session.CreateTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: cache.CreateTables},
	{Name: "0001_01_01_000002_create_jobs_table", Run: queue.CreateTables},
	{Name: "2026_12_06_000000_create_houses_tables", Run: createHousesTables},
	{Name: "2026_12_06_000001_create_record_tables", Run: createRecordTables},
	{Name: "2026_12_07_000000_add_guests_plans_and_reminders", Run: addGuestsPlansAndReminders},
	{Name: "2026_12_07_000001_create_connections_tables", Run: createConnectionsTables},
}
