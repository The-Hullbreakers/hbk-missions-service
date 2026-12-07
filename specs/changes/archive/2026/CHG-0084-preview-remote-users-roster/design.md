# CHG-0084 design — decoupled users source and HandlerName rosters

## Source/destination decoupling

`main()` resolves three independent targets:

- destination: `--table` + `--endpoint-url` (or ambient AWS when the endpoint
  is omitted), unchanged from CHG-0074;
- users table: `--users-table` (default `hbk-users`) + `--users-region`
  (default `--region`);
- users transport: the destination endpoint by default, or ambient AWS when
  `--users-remote` is passed.

The ordering matters for credentials: `users_env = dict(os.environ)` is
captured **before** the loopback branch overwrites
`AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` with the `test`/`test` pair. The
`AWS` helper gains an optional `env` snapshot; when set, every `aws` CLI
subprocess runs with exactly that environment (plus `AWS_PAGER=""`), so the
remote users scan authenticates as the operator while destination writes keep
their existing credential rules.

`remote` (destination on ambient AWS) still gates `--apply` behind
`--confirm-remote` and never creates remote tables — unchanged.

## Roster identity

`active_users` now projects `HandlerName` alongside `PK`/`SK`/`Status` and
returns the sorted set of non-empty `HandlerName` values of active members.
The mid-season scenario, `--users` validation and the identity re-check all
operate on usernames, matching what the game displays and what staging-auth
local stacks resolve. Rows without `HandlerName` (service accounts, partial
profiles) contribute nothing rather than falling back to internal ids.

`build_scenario`, `plan_mid_season_load` and convergence are untouched: the
roster is still a sorted list of strings; only the strings' meaning changed
from internal ids to usernames.

## Alternatives considered

- Reading `HandlerName` only when `--users-remote` is set: rejected — the
  roster identity is a property of the users table, not of the transport;
  splitting behavior by flag would make local and remote rosters diverge.
- Keeping PK-derived ids and mapping to usernames later: rejected — preview
  rows store the roster strings directly as recipient identities; emitting
  usernames at the source keeps every downstream artifact consistent.
- Passing ambient credentials by not setting dummy env vars at all: rejected
  — the loopback destination still needs deterministic dummy credentials and
  metadata disablement; a captured snapshot isolates the two concerns.
