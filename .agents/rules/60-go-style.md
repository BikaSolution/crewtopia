# Go Style Rules

## Naming

- No stuttering: `staff.Store`, not `staff.StaffStore`.
- Initialisms: `ID`, `URL`, `JSON`, `HTTP`, `CSRF`, `CSV`, not `Id`, `Url`, `Json`.
- Each feature exports `Store`, `NewStore`, `Handlers` and `NewHandlers`. Handler methods are
  verbs or page names: `List`, `NewForm`, `Create`, `EditForm`, `Update`, `Delete`.

## Code Style

- Early returns; the golden path stays least nested.
- Prefer `var x T` over `x := T{}` for zero-value declarations.
- Group imports as stdlib / external / internal (`crewtopia/...`).
- Use the current stdlib: `for i := range n`, `slices`, `maps`, `sync.WaitGroup.Go`, and Go 1.27
  `new(expr)` for a pointer to a value. No `ptr` helpers.
- `gofmt`, `go vet ./...` and `golangci-lint` (`.golangci.yaml`) clean.

## Data Passing

- Structs passed by value; return pointers only when nil carries meaning (`Assignment.StaffID` is
  `*int64` because nil means unfilled).
- Row IDs are `int64` from SQLite. Kratos identity IDs are strings.
- `context.Context` is the first parameter of every Store and Kratos method. Use the request's context.
- Weekdays are `weekday.Mask` bits, stored as one column. Use the `weekday` helpers, never raw numbers.
- Times of day are `"HH:MM"` strings; compare them through `clockMinutes`. Dates are `YYYY-MM-DD`.
- Configuration comes from `CREWTOPIA_*` environment variables, read in `cmd/server/main.go` only.

## Logging

- Stdlib `log`, as `log.Printf`. Put the path and every error through `%q` (`10-security.md`).
- Never log secrets, personal data or bodies.
