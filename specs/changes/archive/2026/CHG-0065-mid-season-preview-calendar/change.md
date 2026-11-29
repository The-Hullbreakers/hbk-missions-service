---
change_id: CHG-0065
change_title: Mid-season preview calendar
title: Give the local mid-season preview a fixed competition window
status: archived
risk: L2
context_scope: none
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
change_path: specs/changes/archive/2026/CHG-0065-mid-season-preview-calendar/
primary_workflow: WORKFLOW-COMMON_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
execution: sequential
max_parallel_agents: 1
verified_at: 2026-11-28
source_revision: 6cda409+reviewed-uncommitted-diff
validation_status: passed
archive_path: specs/changes/archive/2026/CHG-0065-mid-season-preview-calendar/
reviewer: user-approved-final-review-2026-11-28
---

# CHG-0065 — Mid-season preview calendar

## User story

US-0065-001 — Preview a mid-season competition window: As a product reviewer, I want
the local mid-season preview to carry a competition calendar anchored near its
midpoint, so countdowns and seasonal readers show realistic remaining time without
touching real schedules.

## Observed starting state (read-only, 2026-11-28)

- Loopback DynamoDB Local `http://localhost:8000` is running with the existing
  `hbk-missions-preview-mid-season` table; apart from the calendar, its desired rows
  already match the generator, but it holds 6 OFFER, 12 DEFINITION, 1 CONTRACT and
  1 PLAYER_ACTIVE rows unrelated to the generator — the existing conflict guard must
  continue to reject this table.
- The reviewer already configured the local preview season row with
  `StartsAt 2026-11-18T00:00:00Z`, `ScheduleActiveDays 21`, `ScheduleOffDays 7`,
  series prefix `preview-mid-season`, iteration 0; the row stays nonofficial ACTIVE.
- `seed_season_scenarios.py` has no notion of a season calendar: `build_scenario`
  emits a bare `SEASON/preview-mid-season` row (State ACTIVE, Official false), so a
  reload without a calendar fails the unchanged-row comparison.

## Scope and decision

- Pure planning module `scripts/season_scenario_calendar.py` decides the calendar:
  a fresh or legacy-unscheduled preview anchors `StartsAt` ten days before load
  (midpoint of the 21-day window); a previously scheduled preview keeps its stored
  start; anything else fails closed.
- Guarded legacy migration: only an existing row exactly equal to the bare desired
  season may gain missing calendar fields, through a conditional `update-item`
  requiring `attribute_not_exists` on all seven calendar attributes — conflicting
  data is never overwritten.
- `seed_season_scenarios.py` reports `calendar_pending` for mid-season dry-runs;
  `--apply` runs the guarded update before missing-row inserts and keeps the strict
  post-apply verification. Other phases' output contract is unchanged.
- Docs explain: the start is fixed after the initial load (it can age out), other
  phases unchanged, no use for real schedules, dry-run stays read-only.

## Risk, gates, and rollback

L2: controlled update of local persistence fixtures; no trust-surface expansion, no
service production, cloud role, CI or API change. Security role: `none` — the script
still only reaches loopback DynamoDB Local fixed preview tables, reads identity IDs
unchanged, and fails closed on divergence. Execution sequential; no parallel tracks,
context checkpoint, coverage/mutation/E2E gates selected for this Python tooling
scope.

Gate 1 approved by the user (`si`, 2026-11-28) for the complete plan covering
generation, reload, guarded legacy migration, conflicts and real read-only
verification. Scoped technical Gate 3 (CLI/local harness boundary) recorded PASS
after RED. Final human review approved 2026-11-28, authorizing canonical
consolidation of REQ-SCC-019 and this archive.

Rollback = revert the three scripts and tests; no table mutation needed — existing
guards already reject any divergent preview data.

## Canonical proposal (applied on approval)

Modify REQ-SCC-019 with: the local mid-season preview is anchored near its
competition midpoint with a 21-day active window and 7-day break; reapplying
preserves its anchor, and only an otherwise-matching, unscheduled legacy mid-season
fixture can gain missing calendar fields on explicit apply.

## Current evidence

- RED (2026-11-28): `python3 -B -m unittest discover -s tests/unit/seeds -p
  'test_*season*calendar*.py'` — 8 tests, 7 failed: planner ModuleNotFoundError
  `season_scenario_calendar` (4), CLI `KeyError: 'calendar_pending'` on dry-run
  and apply error through existing `main` (3). `-p
  'test_season_scenario_transport.py'` — 6 tests, 2 errors: ImportError
  `update_mid_season_calendar`. Scoped Gate 3-BOUNDARY recorded PASS: boundary
  is CLI/local harness, RED reasons match the intended absence, no scope creep.
- GREEN (2026-11-28): `python3 -B -m unittest discover -s tests/unit/seeds` —
  46/46 passed.
- Real read-only check (2026-11-28): `python3 -B
  scripts/seed_season_scenarios.py --scenario mid-season` against running
  DynamoDB Local :8000 — exit 1, "Local preview rejected" (expected: live table
  holds unrelated OFFER/DEFINITION/CONTRACT/PLAYER_ACTIVE rows); no writes, no
  `--apply` attempted, no services restarted.
- BLUE (2026-11-28): test isolation fix — `mock.patch.dict(os.environ)` now wraps
  the CLI run so `main`'s `AWS_*`/`AWS_PROFILE` mutations cannot leak between
  tests; `# Arrange`/`# Act` comments split; no behavior changes. Re-run
  `python3 -B -m unittest discover -s tests/unit/seeds` — 46/46 passed. File
  lines 39/110/81 scripts, 102/110/119 tests — all <150; ASCII; duplicate
  detection preserved via exact-match replacement in `compared`; `strptime`
  enforces the exact `%Y-%m-%dT%H:%M:%SZ` own format.
- Isolated transport smoke (2026-11-28): new owned ephemeral
  `amazon/dynamodb-local:2.2.1` container on ephemeral loopback port 51217
  (never the shared :8000 platform; stopped via shell trap after the run —
  verified gone). Seeded `hbk-users` + legacy bare season row, then:
  dry-run → `calendar_pending` true, no writes; `--apply` → guarded update set
  21/7 on the row, `Official`/`State` unchanged; repeat `--apply` → pending 0,
  `calendar_pending` false, row identical. Output: "isolated DynamoDB Local
  smoke: dry-run unchanged, legacy apply 21/7, repeat idempotent" (exit 0).
- `git diff --check` — clean.
- Repository `tools/validate-sdd-change.sh` is the Go quality gate (no
  --risk/--files support; attempted `docker compose` recreate and hit a name
  conflict on `hbk-missions-s3-test` before any check ran — not re-run).
  Catalog validator `/Users/chiro/Projects/agent-rules/tools/
  validate-sdd-change.sh --root "$PWD" --risk L2 --files <11 changed paths>` —
  PASS ("SDD structural evidence for risk L2", pre-archive run on the
  active-path manifest). Post-archive re-run on the moved manifest fails only on
  artifact location: the validator recognizes `specs/changes/active/*` paths
  exclusively and has no archive-path handling; substance is unchanged.
- Coverage/security applicability: `coverage_scope: none` — no Go production
  touched; this is a Python local-only dev fixture and the repo gate only
  measures Go, with no Python-native coverage tooling installed, so no service
  threshold is claimed. Mutation gate not selected: no business logic or
  production service changed; the local guard was directly exercised at the
  actual database boundary by the isolated smoke above. `security_role: none`
  — no cloud roles/CI/access changes.
- Rollback caveat: the old loader rejects a calendar-bearing fixture as
  divergent data; rolling back the code alone leaves existing preview data
  untouched by design.

## Rollback

Revert `seed_season_scenarios.py`, `season_scenario_local.py`, the new calendar
module, tests and doc hunks. Preview tables themselves are never mutated by this
change without explicit `--apply`.

## Final approval and archive

User approved the final evidence and REQ-SCC-019 delta on 2026-11-28 (`si`). The
canonical spec and index now reference this change. `context_scope: none`: the
preview guide and canonical requirement capture durable behavior; no context
snapshot needed.
