# Contributing to Honeydew

Thanks for helping. Honeydew is a [Laravel for Go](https://laravel.com/go) app with an Inertia, React, and TypeScript frontend. [AGENTS.md](AGENTS.md) describes the layout and the conventions, and the README's "Working on it" section gets it running.

## Bugs and ideas

Issues are turned off. Send a pull request instead, written by you or your agent:

- **A bug:** a failing test that shows it is the best report, with the fix if you have one. Say what you did, what you expected, and what happened, plus your version and how you run it.
- **A small idea:** a pull request that makes the change and says what you were trying to get done.
- **A large idea:** start a [discussion](https://github.com/Hudsonville-Digital-Foundry/honeydew/discussions) first, so we can talk it through before anyone writes it.

Honeydew stays small on purpose: one household per install, one container, one SQLite file, so ideas that keep it that way have the best chance.

## Pull requests

- Keep a pull request to one change.
- Run the checks CI runs: `gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run types:check`, and `npm run check`.
- Add or change a feature test in `tests/feature` for behaviour you change.
- Anything you can do on a page should be something Claude can do over MCP too, through the same forms and rules. MCP tools never delete.
- Copy is plain and specific, in sentence case, with no em dashes or exclamation points.

## AI-assisted contributions

Most of Honeydew is written with AI coding agents, and contributions made that way are welcome. You're responsible for what you send: read the diff, run the checks, and say in the pull request if an agent wrote most of it.

## Security problems

Don't open a public pull request or discussion about a vulnerability. [SECURITY.md](SECURITY.md) explains how to report one privately.

## License

By contributing, you agree that your contribution is licensed under the AGPL-3.0 ([LICENSE](LICENSE)), the same as the rest of Honeydew.
