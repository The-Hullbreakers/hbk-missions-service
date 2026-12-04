---
change_id: CHG-0074
title: Mid-season preview with real per-environment rosters and a guarded remote target
status: archived
archive_path: specs/changes/archive/2026/CHG-0074-mid-season-real-roster-remote/
verified_at: 2026-12-03
source_revision: dd85c3c0cf8aaa01fd82788ba8f07c30978623bb
risk: L2
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
execution_mode: sequential
primary_workflow: WORKFLOW-COMMON_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
base_commit: dd85c3c0cf8aaa01fd82788ba8f07c30978623bb
context_scope: none
---

# CHG-0074 — Real-user mid-season competitors on local and staging

## User story

US-0074-001: As a maintainer, I want the mid-season scenario loader to build its
competitor roster from real user profiles of the target environment — an
explicit `--users` list or the active members of a chosen users table — and to
apply it to a guarded remote table such as `hbk-missions-stg`, so the preview
leaderboard shows real players instead of whatever test leftovers happen to be
active in local `hbk-users`.

US-0074-002: As a maintainer, I want re-applying a scenario to converge
preview-owned rows (contracts and merit credits whose identities start with
`preview-`) by deleting stale ones and inserting the desired ones, while rows
that do not belong to the preview (real contracts, read-model rows, ranked
acknowledgements) are left untouched.

## Origin and approval

Gate 1: the complete plan — explicit/per-environment real roster, guarded remote
destination selection reusing the `--confirm-remote` contract of CHG-0069,
preview-owned row convergence, documentation and seed test plan — was
explicitly approved by the requester on 2026-12-03 before any spec writes or
RED.

## Scope

- `scripts/seed_season_scenarios.py`: `--table`, `--users-table`, `--region`,
  `--users` and `--confirm-remote` arguments; remote mode when `--endpoint-url`
  is omitted and `--table` is given; dummy credentials forced only for loopback
  endpoints; explicit rosters verified `active` in the users table; stale
  preview-owned rows deleted before missing rows are inserted.
- `scripts/season_scenario_model.py`: `validate_target` accepts an explicit
  destination table; new `plan_load` returns pending inserts plus stale
  preview-owned deletes and tolerates foreign rows; mid-season requires at
  least one real user instead of three.
- `scripts/season_scenario_local.py`: `delete_rows` batched transact deletes;
  `update_mid_season_calendar` accepts the approved destination table instead of
  only the fixed local preview table.
- `scripts/season_scenario_calendar.py`: mid-season planning propagates stale
  preview-owned rows.
- `tests/unit/seeds/`: updated minimum-roster, calendar-table and target tests;
  new coverage for `plan_load`, `delete_rows`, `--users` and `--confirm-remote`.
- `docs/LOCAL-SEASON-PREVIEWS.md`: remote usage, real-roster semantics and the
  foreign-row preservation contract.
- Data operations on approval: local `hbk-missions-preview-mid-season` with the
  real local roster; `hbk-missions-stg` with the seven active
  `hbk-users-staging` members.

## Non-goals

- No writes to `hbk-users*` tables; user profiles are read-only inputs.
- No changes to catalog seeding (`seed_missions.py` contract unchanged).
- Foreign rows are never modified nor deleted; only `preview-*` contracts and
  merit credits are converged.
- No production Lambda code, IAM, secrets, CI or dependency changes.
