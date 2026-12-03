# CHG-0074 design — real rosters, remote target, preview convergence

## Destination selection

`main()` resolves the destination before any AWS call:

- `--endpoint-url` absent + `--table` absent: loopback default
  `http://localhost:8000` + fixed `hbk-missions-preview-<scenario>` (unchanged).
- `--endpoint-url` present: same loopback validation as today; `--table`
  overrides only the table name.
- `--endpoint-url` absent + `--table` present: ambient AWS destination;
  `--apply` requires `--confirm-remote` via `parser.error`, classified with the
  same loopback rules as `seed_missions.is_remote_target`. Remote tables are
  never created — `table_exists` must succeed and `validate_schema` runs.

`--users-table` (default `hbk-users`) and `--region` (default `us-east-1`)
select where the roster is read; both accept the same endpoint so local and
remote deployments pair naturally (`hbk-missions-stg` + `hbk-users-staging`).

## Roster resolution

`--users id,id,...` pins the roster explicitly for environments whose active
member table mixes real and generated accounts (local `hbk-users`). Every id
must appear in the scanned active set or the load is rejected. The existing
"identity changed during load" re-read is generalized: the roster is resolved
again immediately before the first write and must equal the first resolution.
Without `--users`, behavior is unchanged.

`build_scenario` now requires `>= 1` user (was 3): a real-only roster may hold
a single member; categories still cycle deterministically over sorted ids.

## Preview-owned convergence

`plan_load(existing, desired)` replaces `missing_items` on the CLI path:

- desired duplicates -> reject;
- existing row with a desired identity that differs:
  preview-owned (`PK` in `CONTRACT`/`MERIT_CREDIT` and `SK` prefix `preview-`)
  -> stale delete + reinsert; otherwise -> reject (REQ-0074-004);
- existing preview-owned row with no desired identity -> stale delete;
- existing foreign row (real contracts, `PLAYER_*`, `RANKED_ACK`, other
  seasons' offers) -> tolerated, never touched;
- desired rows not found -> pending inserts.

`delete_rows` removes stale keys via `transact-write-items` batches of 100,
mirroring `insert_missing`. Order on `--apply`: optional table creation
(loopback only) -> roster re-check -> deletes -> inserts -> guarded calendar
update -> post-verification `plan_load` must be empty.

`plan_mid_season_load` propagates the stale list so the calendar update keeps
landing after all row writes.

`update_mid_season_calendar(aws, update, allowed_table)` keeps the exact
before/after content guard; `allowed_table` defaults to the fixed local
preview table and the CLI passes its validated destination.

## Credentials

The `test`/`test` pair and metadata disablement are forced only for loopback
endpoints. Remote invocations use the ambient AWS CLI credential chain so the
operator's own IAM identity performs — and is audited for — every write.

## Alternatives considered

- Hardcoding the stg roster in a seeds JSON: rejected — `--users` and the
  users-table scan express the same intent without duplicating identity data
  that drifts.
- Keeping the strict "no unexpected rows" rule: rejected — the destination
  tables legitimately hold real activity (accepted contracts, read models,
  ranked acknowledgements); convergence is restricted to preview-owned rows.
- A separate remote-seeding script: rejected — one loader with a guarded
  destination keeps the fixture definition single-sourced.
