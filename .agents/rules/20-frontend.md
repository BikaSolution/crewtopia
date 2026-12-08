# Frontend Rules

The UI is server-rendered HTML with htmx. Templates live in `web/templates/` (partials in
`partials/`), static files in `web/static/`. The image copies `web/` next to the binary.

## Templates

- Render a full page with `webutil.Page` and an htmx partial with `webutil.Partial`. `Page` adds
  the current user and the CSRF token to the data.
- Templates are parsed from disk on every render, so an edit shows without a restart. A template
  that fails to parse fails only at render time: open the page after every template change.
- Template helpers live in `funcMap` in `internal/webutil/render.go`. Add a helper there, not a new mechanism.
- Static links carry `?v={{assetVersion}}`, so a deploy is never hidden by a cached old copy.
- `html/template` only (`10-security.md`).

## Forms and htmx

- Every form that changes state carries the CSRF token: a hidden `csrf_token` field, or an
  `hx-vals` entry for htmx controls.
- Use `POST` for every change; the routes use `POST /<thing>/{id}/delete`, not `DELETE`.
- Event handlers live in `web/static/app.js`. No `onclick=` or other inline handlers, no `hx-on`,
  no inline `<script>`. `script-src 'self'` blocks them.
- The `htmx-config` meta tag in `layout.html` turns off eval, script tags in swaps, indicator
  styles and history. Keep it; an `hx-on`, `js:` value or event filter will not run.

## Style

- CSS lives in `web/static/styles.css`. No `style=` attributes or `<style>` tags: `style-src 'self'`
  blocks them. Use a class.
- No external scripts, fonts, images or CSS. Everything is served from `/static/`.
- Plain HTML, CSS and a little JS. No npm, no framework, no build step.
- The roster has a print layout (`partials/print_table.html`). Check it after a roster change.

## Check it

After a UI change, open the page (`README.md`, "Reaching services locally") and use it: the full
page, every htmx swap and print preview, with a narrow window (375px) as well as a wide one.
