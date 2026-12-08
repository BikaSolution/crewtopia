# Crewtopia

> **For AI agents**: Read this file first, then **always consult `.agents/rules/` before writing or modifying any code**. The rules are the authoritative source for how this codebase must be written.

Crewtopia is a small, self-hosted shift roster for one team. Managers set up the shifts and a
staff pool (who can work which shift, on which days, and how keen they are), then generate a
week's roster in one click and adjust it by hand. Anyone with the link can view the roster; only
signed-in users can change anything. It runs as a Docker Compose stack: Ory Kratos (logins), the
Go app, Ory Oathkeeper (the access proxy in front of the app) and `cloudflared`.

Crewtopia is free and open source (MIT, see `LICENSE`), made by BikaSolutions.

**Out of scope**: payroll, time clocks, shift swapping between staff, several teams, a JavaScript
build step or framework. Say no to these unless the human asks for them.

## Security and Privacy First (CRITICAL)

**Security and privacy are the biggest concern in this project.** They come before features,
speed and convenience. When in doubt, choose the option that keeps data safer and smaller.

The app is on the internet. It holds staff names and phone numbers, and its logins can invite
new users. The app trusts identity headers set by Oathkeeper, so the network layout is part of
the security model.

- **Think about security on every change.** Before you write code, ask: what input is untrusted
  here, what secret passes through, what can an attacker reach? Write the answer in the PR.
- **Run a security audit** before every PR, after every dependency change and at least once a
  month: the scanners in the Quick Reference and the `security-auditor` agent.
- **Fix or escalate.** A security finding is never "later". Fix it in the same change, or stop and
  tell the human.
- **Protect personal data.** Staff names, phone numbers and login emails belong to real people.
  Collect only what a feature needs, show contact details only to signed-in users, and send
  nothing off the host. No analytics, telemetry, trackers or third-party requests.
- The full rules are in `10-security.md`. They override every other rule.

## Non-negotiables

1. **Security and privacy first.** See above and `10-security.md`.
2. **Keep the layout.** One package per feature under `internal/`, mirrored from the existing code (`00-repo.md`).
3. **Minimal dependencies.** `modernc.org/sqlite` is the only direct module. Everything else is stdlib.
4. **Never trust identity from anywhere but Oathkeeper's headers**, and never make the app reachable without Oathkeeper.
5. **Minimal comments** (`70-comments.md`).
6. **Tests use stdlib `testing` only** (`50-testing.md`).
7. **Never exhaust the machine.** Heavy commands run with caps (see Agents below).
8. **Nothing private goes public.** The repo is public: no secrets, tokens, personal emails,
   internal hostnames, or names of other companies, repos or services.

## Quick Reference

| Action | Command |
| --- | --- |
| Test | `go test -race ./...` |
| Format | `gofmt -l .` must print nothing |
| Vet | `go vet ./...` |
| Lint | `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...` |
| Modules | `go mod verify && go mod tidy -diff` |
| Known CVEs | `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` |
| Insecure patterns | `go run github.com/securego/gosec/v2/cmd/gosec@latest -quiet ./...` |
| Check the compose file | `docker compose --env-file /dev/null config -q` (CI sets dummy values for the required variables) |
| Build the image | `docker build -t crewtopia .` |
| Run the stack | See "Running it" in `README.md` (needs `.env` and `deploy/kratos/secrets.yml`: the human's job) |

CI (`.github/workflows/ci.yml`) runs all of these on every PR, plus gitleaks, an image scan
(osv-scanner), actionlint and zizmor. `audit.yml` runs the latest scanners monthly and opens an
issue when one fails.

## Layout

```tree
cmd/server/
  main.go                    # Wiring: env config, DB, stores, handlers, routes, http.Server
  middleware.go              # Security headers, body cap; X-User-* headers from Oathkeeper into authctx
  healthcheck.go             # `server -healthcheck`, for the image's health check
internal/
  staff/, shift/             # <feature>.go (Store: SQL) + handlers.go (HTTP)
  roster/                    # Roster generation, editing, CSV export, print tables
  seed/                      # Sample data for an empty install (super admin only)
  admininvite/, authui/      # Invite logins through the Kratos admin API; login, recovery and settings pages
  kratos/                    # Kratos public and admin API client
  authctx/                   # The current user in context.Context; RequireSuperAdmin
  webutil/                   # Template rendering, CSRF, error responses
  weekday/                   # Weekdays as a bit mask
  db/                        # Opens SQLite and applies schema.sql (embedded)
web/templates/, web/static/  # html/template pages and partials; htmx, app.js, CSS, icons
deploy/kratos/, deploy/oathkeeper/  # Kratos config and identity schema; Oathkeeper rules
Dockerfile, docker-compose.yml       # Distroless image; the four-service stack, no published ports
```

## How it works

1. `cloudflared` forwards every request to Oathkeeper. It shares only the `edge` network with
   Oathkeeper, so it cannot reach the app or Kratos.
2. Oathkeeper matches the request to a rule in `deploy/oathkeeper/access-rules.yml`. Public pages
   pass through. Protected pages need a Kratos session; Oathkeeper then sets `X-User-Id`,
   `X-User-Email` and `X-User-Role` and forwards to `app:8080`.
3. The app reads those headers (`requireTrustedHeaders`), checks the CSRF token on every unsafe
   method (`webutil.RequireCSRF`), and super-admin actions also check the role (`authctx.RequireSuperAdmin`).
4. Handlers call their feature's `Store`, which runs SQL on the one SQLite connection.
5. **Generate** fills each shift of the week with someone who can work it and is available that
   day. A higher desire wins more often, back-to-back shifts are avoided, and no one gets two
   overlapping shifts (`roster.assignDay`).

## Deploy

There are no releases or tags. The human pulls `main` on the host and runs
`docker compose up -d --build`. `.env` and `deploy/kratos/secrets.yml` on the host hold the
secrets; agents never read or write them.

## Rules — Read Before Writing Code

| Rule | When to apply |
| --- | --- |
| `00-repo.md` | Any change: layout, packages, dependencies, schema |
| `10-security.md` | **Always**: secrets, personal data, trusted headers, untrusted input, deploy, CI |
| `20-frontend.md` | Editing `web/` or `internal/webutil/` |
| `30-errors.md` | Defining or returning errors |
| `50-testing.md` | Writing or updating tests |
| `60-go-style.md` | All Go code: naming, data passing, logging |
| `70-comments.md` | Writing any comment: keep them rare and short |
| `80-code-review.md` | Reviewing a change: how findings are graded |

## Agentic Coding Structure

`.agents/` is the single source of truth: `rules/`, `skills/` (`create-pr`), `agents/`
(`convention-reviewer`, `security-auditor`).

| Symlink | Points to |
| --- | --- |
| `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` | `.agents/AGENTS.md` |
| `.claude/rules`, `.claude/skills`, `.claude/agents` | `../.agents/rules`, `../.agents/skills`, `../.agents/agents` |

Edit the target, never the link. Keep them symlinks: a copy drifts. If a copy or checkout turns
them into plain files, check they match their target, then restore the links.

### Subagents

- Subagents are allowed. Run **at most two at a time**, and only for independent work.
- A subagent gets the same rules. `convention-reviewer` and `security-auditor` spawn none.
- Do not run the same work yourself while a subagent does it.

### Machine safety

The developer's machine runs their editor too. A runaway command can take it down.

- On Linux, run long or heavy commands (scanners, `docker build`, a large test run) in their own
  cgroup, so an overflow kills only that command:
  `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 <command>`.
- Ask the human before you run anything that can use more than 4 GB or run for more than 10 minutes.
- If a command is killed (exit 137 or 143), stop. Find the cause before you run it again.
