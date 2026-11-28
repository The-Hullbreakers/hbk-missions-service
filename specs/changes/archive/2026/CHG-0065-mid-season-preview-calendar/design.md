---
change_id: CHG-0065
artifact: design
status: archived
updated: 2026-11-28
---

# Design — Mid-season preview calendar

## Domain / Application

- Not affected — Python local seed tooling only; no Go service code, ports or
  use cases. `depends_on_test_layer: none`; boundary = CLI/local harness.

## Planning (season_scenario_calendar.py)

- `MID_SEASON_ID`/`MID_SEASON_TABLE` constants; `CALENDAR_DURATIONS` holds the four
  fixed fields; `CALENDAR_FIELDS` adds `StartsAt` and both legacy week fields for
  the absence guard.
- `plan_mid_season_load(existing, desired, now)`:
  - `saved is None` (fresh load) or `saved == base` (legacy unscheduled row that
    otherwise matches) → anchor `now-10d` at UTC midnight.
  - Scheduled row → reuse its stored `StartsAt`; invalid/missing start raises.
  - Builds `planned` (desired with scheduled season) and `compared` (existing with
    the scheduled season only when it exactly equalled `base`, so a divergent
    duplicate still trips the guard), then delegates conflict/duplicate detection
    to `missing_items`; `None` becomes the existing ValueError.
  - Returns `(planned, pending, calendar | None)` — the calendar only when a legacy
    upgrade is pending.

## Transport (season_scenario_local.py)

- `update_mid_season_calendar(aws, calendar)` rejects any table/key other than the
  fixed mid-season preview and any payload other than exactly `StartsAt` plus the
  `CALENDAR_DURATIONS` values, then sends one `update-item` with aliased
  `#fieldN` names for all seven fields, `attribute_not_exists` conditions for all
  seven, `#state = :active`, `Official = :unofficial`, `attribute_exists(PK)`.

## CLI (seed_season_scenarios.py)

- Mid-season plans via the new module; other scenarios keep `missing_items`
  directly. Output gains `calendar_pending` only for mid-season. Apply order:
  schema/identity re-check → guarded calendar update → `insert_missing` → strict
  `missing_items(scan, desired) == []` verification.

## Test strategy

- TEST-0065-001 pure planner cases (`tests/unit/seeds/test_mid_season_calendar.py`).
- TEST-0065-002 CLI dry-run/apply/conflict with hand-written fakes
  (`tests/unit/seeds/test_mid_season_calendar_cli.py`).
- TEST-0065-003 transport contract on `LocalAWSFake`
  (`tests/unit/seeds/test_season_scenario_transport.py`).
- Real evidence: read-only dry-run against the running DynamoDB Local — expected
  safe conflict rejection because the live table holds unrelated rows.

## Security / cost

- No identity, authorization, secrets, cloud or CI changes; loopback-only target
  guard unchanged. Conditional update cannot move an existing calendar or run on a
  changed row state. No real-data writes outside explicit local `--apply`.
