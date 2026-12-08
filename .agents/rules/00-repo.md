# Repo Overview

- Go 1.27. One service: a server-rendered web app on SQLite, behind Ory Oathkeeper and Kratos.
- Keep the existing layout. When unsure how to lay something out, find the closest existing code
  and mirror it.
- Prefer the smallest change that satisfies the request.

## Study the Code Before Changing It

Read the file you will change, its test, and the same file in a similar feature (`staff` and
`shift` are the plainest). Mirror what is there. Do not add a new pattern when one exists.

## Keep It Flat (KISS)

- Add code to the existing file. Do not create a new file, folder or package for a small feature.
- Split only when a file is unmanageable, not "for later" and not for neatness.

## Package Layout

One package per feature under `internal/`:

```sh
cmd/server/main.go            # Wiring only: env config, DB, stores, handlers, routes, server. No logic.
cmd/server/middleware.go      # Security headers and the trusted identity headers
internal/<feature>/<feature>.go  # Types and a Store (SQL). No net/http.
internal/<feature>/handlers.go   # Handlers: parse the form, call the Store, render
internal/webutil/             # Rendering, CSRF, error responses: shared by every handler
internal/authctx/             # The current user; RequireSuperAdmin
internal/kratos/              # The only code that talks to Kratos
internal/db/                  # Opens SQLite; schema.sql
```

- A Store gets its `*sql.DB` (and any other Store it needs) through `NewStore`. Handlers get
  their Stores through `NewHandlers`. `cmd/server/main.go` wires them.
- SQL lives in Stores. Handlers never run SQL.
- Logic that does not need the database is a plain function that takes its inputs, so a test can
  call it (`roster.assignDay` takes the staff, the shifts and a random source).
- A new route goes in `cmd/server/main.go`. If it needs a login, register it on `protected` (behind
  `requireTrustedHeaders` and `RequireCSRF`), **and** add or extend a rule in
  `deploy/oathkeeper/access-rules.yml`. Oathkeeper needs exactly one rule to match each request.

## Database

- One SQLite file and one connection (`SetMaxOpenConns(1)`), with foreign keys on.
- `internal/db/schema.sql` runs on every start. Every statement must be safe to run again:
  `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`.
- SQLite has no `ADD COLUMN IF NOT EXISTS`. A new column needs a guarded step in `db.Open` that
  checks `PRAGMA table_info` first. A rename or a drop needs the human's OK and a plan for the live data.
- Queries use `?` placeholders. Never build SQL from input.

## Dependencies (CRITICAL)

- `modernc.org/sqlite` (pure Go, no cgo) is the only direct module. Everything else comes from
  the stdlib: `net/http`, `html/template`, `database/sql`, `encoding/json`, `log`.
- Need another module? Stop and ask the human. A new direct dependency without that OK is a
  **Blocker** in review. Every dependency is attack surface (`10-security.md`).
- No npm, no `package.json`, no bundler, no frontend framework, no CDN links. htmx is vendored in `web/static/`.
- Code copied in from elsewhere: copy only what is used, check its licence allows it, and keep no
  names of private code it came from.
