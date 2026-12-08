# Error Handling Rules

## Wrapping

- Wrap with `fmt.Errorf("<what failed>: %w", err)`: `fmt.Errorf("get staff %d: %w", id, err)`.
  Never discard the underlying error.
- Classify with `errors.Is`. "Not found" is `sql.ErrNoRows` from the Store; a handler turns it into `http.NotFound(w, r)`.
- A package that needs its own error to classify defines a sentinel in that package:
  `var ErrNoShifts = errors.New("roster: no shifts")`. Do not add one before something checks it.

## HTTP

- A database or internal failure: `webutil.ServerError(w, r, err, "<what failed>")`. It logs the
  detail and sends a generic message.
- A Kratos failure: `webutil.UpstreamError(w, r, err, "<what failed>")`. Its errors can hold internal URLs.
- Bad input: `http.Error(w, "<message we wrote>", http.StatusBadRequest)`. A parse error from
  `parseForm` is ours and may be shown. Never send `err.Error()` from the database, Kratos or the network.
- A write after the headers are sent (CSV export) can only be logged. Check `cw.Error()` and log it.
- `log.Fatal` and `panic` only in `main` and at start-up.
