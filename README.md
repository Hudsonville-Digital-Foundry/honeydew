# Honeydew

The record of your house: every room, what's in it, what it needs, and what's been done to it. When you move, the record stays with the house.

The home screen is your house in cross-section, drawn from your own rooms. A light is on in any room where something is due. A dark house means nothing needs you.

## What's in it

- **Rooms and things.** Each has facts worth looking up later, like a filter size or a wall color. Search answers with the fact itself.
- **Upkeep** that comes round again, every few months or tied to a month. Setting up a house fills in a schedule for what you say it has.
- **Jobs** with an end, from a dripping faucet to finishing the attic, with steps, a budget and costs.
- **A timeline** of everything that's happened, written as you mark things done.
- **Papers and people.** Manuals, receipts, photos, and who to call.
- **A calendar feed**, so reminders come from the calendar you already use.
- **A house file.** Download the whole record as one zip. The next owner imports it into their own Honeydew, or opens `index.html` inside it and reads it in a browser. Costs and people can be left out.

One install is one household, with as many houses as you like.

## Running it

You need Docker. Set `APP_URL` to the address you'll open it at:

```shell
APP_URL=http://192.168.1.20:8000 docker compose up -d --build
docker compose logs honeydew
```

Open the address. The setup page asks for a code, which appears in the log once you've opened the page.

Behind a reverse proxy that handles HTTPS, set `APP_URL` to the https address and `TRUSTED_PROXIES` to the proxy's address or network, such as `172.16.0.0/12`.

### Backups

Everything is in the `honeydew` volume: one SQLite database, the uploaded files, and the app key. Stop the container before copying the volume, so the database is complete. Keep the volume on a local disk, because SQLite's locking doesn't work over NFS or SMB.

### A forgotten password

```shell
docker compose exec honeydew entrypoint member:password you@example.com
```

## Working on it

Honeydew is built with [Laravel for Go](https://laravel.com), Inertia, React and Tailwind. You need Go 1.27 and Node.js 22.

```shell
cp .env.example .env
npm install
go run . key:generate
go run . migrate
npm run dev
```

`go test ./...` runs the tests, and `npm run check` lints and typechecks the frontend. `AGENTS.md` has the conventions.
