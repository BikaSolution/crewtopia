# Proposed changes

What changed and why.

## Linked issue

`Refs #123` or `Fixes #123`, or `N/A`.

## Security

What input is untrusted, what secret passes through, what can an attacker reach? Paste the
`govulncheck` and `gosec` results and the `security-auditor` summary.

## Routes and data

Does a route or `schema.sql` change? A new protected route needs an Oathkeeper rule, and the
schema must stay safe to run on every start. Write `No route or schema change` or what changed.

## Review goals and guidelines

1. Run the code locally and test the change before you read the code. If it does not work, stop there.
2. Read the new code line by line.
3. Ask about anything that is not obvious.
4. For a large change, meet and have the author walk through it.
