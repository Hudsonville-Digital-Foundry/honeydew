# Honeydew

A self-hosted record of a house, built with Laravel for Go, Inertia, React, TypeScript and Tailwind. Read `README.md` for what it does.

## The idea

- **The house owns everything.** Every record has a `house_id`, so a house can be exported, handed over, or deleted whole. Look records up with `models.Mine[T](r)`, never `model.Query[T]()`, so another house's record is a 404. Check IDs from forms with `models.Links`.
- **Few nouns.** Places, things, upkeep, jobs, entries, papers, people, plans. Before adding a table for a new kind of thing (a breaker panel, a plant), try a `Thing` with facts.
- **History outlives its subject.** Deleting a thing, a person or a member leaves the timeline intact. Finishing work always writes an entry, through `actions`.
- **Guests see what's spelled out.** `handlers/guests` lists every field a guest gets, so a new column never reaches them by accident. Never pass a guest a whole record.
- **A light means something is due.** Yellow (`--lamp`) is used for nothing else.

## Layout

- `models/`: the records and their rules. `models/upkeep.go` decides when something is next due.
- `actions/`: operations shared by handlers.
- `handlers/`: one package per resource, with the standard CRUD actions.
- `starter/`: the rooms, things, plants and upkeep to pick from.
- `notify/`: reminders, by push and email.
- `mcp/`: the MCP server. Its tools go through the same forms and rules as the pages, and none of them delete.
- `housefile/`: the export format and its import. Raise `Format` if older code couldn't read the new one. Treat an imported file as hostile.
- `resources/js/components/sheets.tsx`: every form. `lists.tsx`: every list.

## Conventions

- Check the installed framework's docs before using an API: run `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`. Don't guess from Laravel PHP. The other skills in `.agents/skills/` cover models, validation, auth, testing and the frontend.
- SQLite only.
- Dates on the calendar are `date.Date`, and today is `models.Today(r)`, which is the date at the house.
- Money is whole cents, in fields ending in `_cents`.
- Copy is plain and specific: "Mark done", "Add a room". Sentence case, no exclamation points, no em dashes.
- Phone first: touch targets are at least 44px and text inputs at least 16px.

## Checks

`gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run types:check`, `npm run check`
