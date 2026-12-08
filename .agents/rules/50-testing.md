# Testing Rules

- Stdlib `testing` only. No testify, no gomock, no other test library.
- One test file per implementation file: tests for `roster.go` go in `roster_test.go`. Add cases
  to the existing table, not a new test.
- Table-driven tests for multi-scenario cases.
- Test data lives in the `_test.go` file. No `testdata/` folders or fixture files.
- A Store test opens a real SQLite file in `t.TempDir()` with `db.Open`. SQLite is in-process,
  so there is no mock database.
- Handlers are tested with `httptest.NewRecorder` and a request that carries the identity through
  `authctx.WithUser`. Never call a real network host; a Kratos test uses `httptest.NewServer`.
- Randomness is injected: `roster.assignDay` takes a `func() float64`. A test uses a seeded source
  (`seededRand`) and runs many seeds to check a rule that must always hold.

## What to test

- Roster rules always get a test: no overlapping shifts for one person, only capable and
  available staff, the desire weighting.
- Security behaviour gets a test: a redirect target (`seed.backTo`), a missing CSRF token, a
  super-admin-only action without the role, a CSV cell that starts with `=`.
- Every limit gets a test that crosses it.

## No Duplicate Tests

- A case is a duplicate if it runs the same code path as an existing case and checks the same thing.
- An existing case misses a field? Add one assert to that case.
- Do not assert values the test set and never changed. They cannot fail.
