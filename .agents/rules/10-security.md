# Security and Privacy (CRITICAL)

Security and privacy are the biggest concern in this project. This rule overrides every other
rule. When a feature and a security or privacy rule conflict, the rule wins, and you tell the human.

## Public repo

The repo is public. Before every commit, check the staged diff for secrets, tokens, private keys,
personal emails, internal hostnames and names of other companies, repos or services. Commits use
the GitHub noreply address. Sample and test data use made-up names and numbers.

## Restrictions

You have NO PERMISSION to access, read, modify, or reference:

- Any `.env` files (`.env`, `.env.local`, `.env.production`, etc.). `.env.example` holds no values and is fine.
- `deploy/kratos/secrets.yml` (Kratos cookie and cipher secrets). `secrets.example.yml` is fine.
- Secrets or sensitive configuration data: the tunnel token, session cookies, recovery links.
- The live database file or its backups. It holds real staff names and phone numbers.

Never suggest reading these files for any purpose.

## Privacy

The app holds personal data: staff names, nicknames and phone numbers, their availability, and
login emails in Kratos.

- **Collect the least.** A new field of personal data needs a reason in the PR and the human's OK.
- **Show the least.** The public roster shows names and shifts only. Contact details appear only
  on signed-in pages. No error or log shows personal data.
- **Keep it out of caches.** Pages answer `Cache-Control: no-store`. htmx history is off
  (`htmx-config` in `layout.html`), so no page lands in the browser's localStorage.
- **Send it nowhere else.** No analytics, telemetry, trackers, external fonts or scripts, or other
  third-party calls, from the server or the browser. `Referrer-Policy: same-origin` keeps paths
  from leaking to other sites.
- **Delete means delete.** Removing a staff member removes their rows. Never add a soft delete
  that keeps contact details.
- **No personal data in the repo.** Tests, sample data and screenshots use made-up people and `555` numbers.

## Identity and the network

The app does not check logins itself. It trusts `X-User-Id`, `X-User-Email` and `X-User-Role`,
which Oathkeeper sets after Kratos accepts the session. That is safe only while nothing but
Oathkeeper can reach the app:

- Never add `ports:` to `docker-compose.yml`. Public traffic arrives only through `cloudflared`.
- `cloudflared` stays on the `edge` network with Oathkeeper only. Never put it on `backend`.
- Kratos, the app and Oathkeeper sit on the internal `backend` network, which has no internet.
- Oathkeeper's management API listens on its own loopback only.
- Never read identity from anything else: no cookie, query value or form field says who the user is.

Every route that changes data or shows private data:

- is registered on `protected` in `cmd/server/main.go`, behind `requireTrustedHeaders` and `webutil.RequireCSRF`, **and**
- has an Oathkeeper rule that needs a session (`cookie_session`). A path no rule matches is refused.
- A super-admin action (invite a login, seed sample data) also calls `authctx.RequireSuperAdmin`.
  Oathkeeper only checks that a session exists, not the role.

The public read-only roster (`GET /roster`) shows names and shifts only. Never add contact
numbers or other staff details to it.

## Every request

- **CSRF.** Every unsafe method needs the token from the `csrf_token` cookie, sent back as a form
  field or htmx value. Never exempt a route.
- **Redirects** go only to local paths. A value from `Referer` or the request becomes a redirect
  only after a check like `seed.backTo` (a single leading `/`, no `//`, no `\`).
- **Bounded input.** `limitBody` in `cmd/server/middleware.go` caps every request body at
  64 KiB. Keep it on the whole mux. Every loop over input has a bound.
- **Server limits.** Keep the `http.Server` timeouts and `MaxHeaderBytes` in `cmd/server/main.go`.
- **Headers.** Every response carries the headers from `securityHeaders` in `cmd/server/middleware.go`:
  a CSP with `'self'` only and no `unsafe-inline` or `unsafe-eval` (scripts and styles), `nosniff`,
  `X-Frame-Options: DENY`, a referrer and a permissions policy, HSTS, and `no-store` on pages.
  Do not loosen them.

## Untrusted text

- HTML comes only from `html/template`. Never `text/template` for HTML, and never cast user data
  to `template.HTML`, `template.JS` or `template.URL`.
- CSV export: every cell a user typed (names, shift names) goes through `csvSafe` in
  `internal/roster/handlers.go`, so a spreadsheet never runs it as a formula.
- Error text to the client is generic or written by us (`30-errors.md`). Kratos errors can hold
  internal URLs: answer them with `webutil.UpstreamError`.

## Kratos

- The admin API (`:4434`) is called only from `internal/kratos`, only for invites, and only by a super admin.
- A recovery link is shown once to the super admin who made it. Never log it or store it.
- Outbound HTTP clients have a timeout. Read a response body with a cap (`decodeJSON`).
- Never put a Kratos response body in an error: an admin error can echo the email, and errors get logged.
- Escape every value that goes into a Kratos URL (`url.Values`).

## Logging

- Log the method, the path with `%q`, what failed and the error with `%q`. `%q` stops a request
  from adding fake lines to the log.
- Never log headers, cookies, query strings, form values, bodies, phone numbers or recovery
  links. A secret or personal data in a log is a **Blocker** in review.

## Deploy

- Every container runs non-root with a read-only root filesystem, no capabilities,
  `no-new-privileges`, and memory, CPU and process limits.
- The image is distroless, pinned by digest, and runs as uid 65532. `.dockerignore` keeps `deploy/`
  (with `secrets.yml`), secrets, data and docs out of the build context.
- Base images are pinned by digest; Dependabot bumps them.
- Secrets reach the containers only from `.env` and `secrets.yml` on the host. Never bake them into the image or a committed file.

## CI and supply chain

- Pin every GitHub Action to a full commit SHA with the version in a comment. Dependabot bumps them.
- Workflows start with `permissions: {}` and grant the least each job needs.
- Pass `${{ }}` values to `run:` through `env:`, never inline.
- `actions/checkout` with `persist-credentials: false`.
- Pin tool versions in `ci.yml`. `audit.yml` is the exception: a monthly scanner must be current.
- Merge Dependabot's security PRs first.

## Security audits

Run an audit before every PR, after every change to `go.mod`, `cmd/server`, `internal/kratos`,
`internal/webutil`, `deploy/`, `Dockerfile`, `docker-compose.yml` or `.github/`, and at least once a month.

1. `govulncheck` and `gosec` (commands in `AGENTS.md`). Fix every finding, or record why it does
   not apply with a `#nosec` comment that names the reason.
2. The `security-auditor` agent (`.agents/agents/security-auditor.md`) over the diff, or over the
   whole repo for the monthly audit.

Report the result to the human: what was checked, what was found, what was fixed.
