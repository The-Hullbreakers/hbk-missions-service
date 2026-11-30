# CHG-0069 design — remote endpoint guard

## Decision

A small pure function in `scripts/seed_missions.py` classifies the destination:

- `is_remote_target(endpoint)` — false only for a well-formed absolute
  `http`/`https` URL whose `urlparse` hostname is `localhost`, `127.0.0.1`, or
  `::1` (same loopback set already used by
  `seed_local_missions.py` and `season_scenario_model.validate_target`).
- Remote means: no `--endpoint-url` at all (ambient AWS), any non-loopback
  hostname, a missing or non-HTTP(S) scheme, an invalid or out-of-range port
  (forced by reading the parsed port), or any URL that fails to parse —
  fail-safe toward remote.

`main()` evaluates the guard immediately after argument parsing, before
`translated_definitions` / `synchronize` / any `AWS(...)` construction, using
`parser.error(...)` (exit code 2, stderr message) consistent with existing CLI
validation style. The message names `--confirm-remote` and the effective
destination.

Only `--apply` is guarded: `--dry-run` never writes and `--render` never
touches AWS.

## CI workflow

Both `deploy-staging` and `deploy-production` synchronization steps add
`--confirm-remote` to the existing `seed_missions.py` invocation. No job,
permission, secret, or environment changes; the flag makes the pre-existing
intentional remote write explicit.

## Alternatives considered

- Interactive confirmation prompt: rejected — breaks non-interactive CI and
  operators can pipe through it habitually; the explicit flag documents intent
  in shell history and runbooks.
- Blocking non-loopback endpoints entirely: rejected — the deploy pipeline
  legitimately writes to real AWS tables.
- Guarding `--dry-run` too: rejected as out of scope — it performs no writes;
  the issue targets write exposure.
