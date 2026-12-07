# Honeydew

The record of your house: every room, what's in it, what it needs, and what's been done to it. When you move, the record stays with the house.

The home screen is your house in cross-section, drawn from your own rooms. A light is on in any room where something is due. A dark house means nothing needs you.

## What's in it

- **Rooms and things.** Each has facts worth looking up later, like a filter size or a wall color. Search answers with the fact itself.
- **Upkeep** that comes round again, every few months or tied to a month. Setting up a house fills in a schedule for what you say it has.
- **Jobs** with an end, from a dripping faucet to finishing the attic, with steps, a budget and costs.
- **A timeline** of everything that's happened, written as you mark things done.
- **Papers and people.** Manuals, receipts, photos, and who to call.
- **Plans.** Draw a room to scale as a blueprint, over a scan or photo if you have one, and see what fits.
- **Guests.** A link for a house sitter, a tenant or a buyer. They see the rooms you pick and can report a problem, which becomes a job.
- **Labels** with a QR code to stick on the furnace, and a printable breaker directory.
- **Reminders** by phone notification or email, or through a calendar feed.
- **Claude.** An MCP server, so you can walk around the house and tell Claude what you see, or describe a room and have it draw the plan.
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

### Email

Reminders and password resets can go out by email. Set these in a `.env` file next to `compose.yml`:

```ini
MAIL_MAILER=smtp
MAIL_HOST=smtp.example.com
MAIL_PORT=587
MAIL_USERNAME=you@example.com
MAIL_PASSWORD=an-app-password
MAIL_FROM_ADDRESS=you@example.com
```

### Phone notifications

These need an https address. On an iPhone, add Honeydew to your home screen and open it from there, then turn notifications on in Settings.

### Claude

Settings has the address to add as a custom connector. claude.ai connects from the internet, so it needs Honeydew at a public https address. Claude Code can connect from inside your network with a token from Settings:

```shell
claude mcp add --transport http honeydew https://house.example.com/mcp --header "Authorization: Bearer <token>"
```

If your public address is behind Cloudflare, turn off its AI bot blocking for that address, or it stops Claude before the request arrives.

### Home Assistant

Settings has a JSON address with how many lights are on and why:

```yaml
rest:
    - resource: https://house.example.com/calendar/<token>/status.json
      scan_interval: 900
      sensor:
          - name: House lights
            value_template: '{{ value_json.lights }}'
            json_attributes: [due, needs, rooms]
```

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

Reminders go out from the scheduler, `go run . schedule:work`.

`go test ./...` runs the tests, and `npm run check` lints and typechecks the frontend. `AGENTS.md` has the conventions.

## License

Honeydew is source available under the [Elastic License 2.0](LICENSE) (ELv2), with an [additional permission](LICENSE-EXCEPTION.md) from Hudsonville Digital Foundry. It is not open source by the OSI definition.

In short:

- You can use, copy, and modify Honeydew for your own houses or business, including giving family, guests and tenants access.
- If you are a property manager, IT provider, or other service business, you can host a separate instance for each of your clients, with its own database, and charge for it.
- You cannot offer Honeydew to the public as a hosted or managed service, run a multi-tenant version of it, or remove its license notices.

This summary is for convenience only. [LICENSE](LICENSE) and [LICENSE-EXCEPTION.md](LICENSE-EXCEPTION.md) are the terms that apply.
