---
change_id: CHG-0075
title: Season preview loader review hardening
status: archived
archive_path: specs/changes/archive/2026/CHG-0075-seed-loader-review-hardening/
verified_at: 2026-12-03
risk: L2
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
execution_mode: sequential
primary_workflow: WORKFLOW-COMMON_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
base_commit: 14059b9f55c3d99f2e3f3bddc7326c79eb7eeac3
context_scope: none
---

# CHG-0075 — Season preview loader review hardening

## User story

US-0075-001: As a maintainer, I want the season scenario loader to refuse
destination table names outside an explicit allowlist — remotely only
`hbk-missions-stg` and `hbk-missions-preview-*`, on loopback additionally
`hbk-missions-local` — so an operator typo or an over-broad `--table` cannot
write preview data into an unrelated or production table.

US-0075-002: As a maintainer, I want preview-row convergence to claim only the
`preview-contract-` identity prefix the loader actually emits, so a real
contract or merit credit whose id happens to start with `preview-` can never
be deleted as stale.

US-0075-003: As a maintainer, I want `--apply` to converge stale deletes and
missing inserts through shared `transact-write-items` batches (divergent
same-key deletes still commit first), so a mid-apply failure leaves a smaller
partial-convergence window and the post-apply verification keeps detecting
any divergence.

US-0075-004: As a maintainer, I want loopback `--apply` to auto-create only
`hbk-missions-preview-*` tables and to require every other allowed table to
already exist, so a mistyped name fails instead of silently creating a new
table, and malformed rows or plans surface as clean rejections instead of
tracebacks.

## Origin and approval

Independent `portfolio-pr-reviewer` review of PR #13 (CHG-0074) reported six
non-blocking findings. The complete plan — table-name allowlist, tightened
preview prefix, shared-transaction convergence, preview-only loopback table
creation, clean error taxonomy, documentation and seed test plan — was
explicitly approved by the requester on 2026-12-03 before any spec writes or
RED. Delivery reuses the open PR #13 branch.

## Scope

- `scripts/season_scenario_model.py`: remote/loopback table-name allowlist in
  `validate_target`; `is_preview_owned` requires the `preview-contract-`
  prefix and tolerates malformed rows.
- `scripts/season_scenario_local.py`: `converge_rows` batches deletes and
  conditional inserts into shared transactions; `active_users` tolerates
  malformed rows.
- `scripts/season_scenario_calendar.py`: missing mid-season season row is a
  clean `ValueError`.
- `scripts/seed_season_scenarios.py`: loopback auto-creation restricted to
  `hbk-missions-preview-*`; CLI error handling covers `KeyError`,
  `IndexError`, `TypeError` and `StopIteration` and reports the cause.
- `tests/unit/seeds/`: name-policy, prefix, convergence, remote-apply guard,
  verify-failure and clean-rejection coverage.
- `docs/LOCAL-SEASON-PREVIEWS.md`: allowed table names, `preview-contract-`
  ownership prefix, convergence atomicity note.

## Non-goals

- No changes to catalog seeding, the Go service, IAM, secrets, CI or
  dependencies.
- No fully atomic multi-transaction apply; the 100-item transaction bound is
  a documented residual.
- No writes to `hbk-users*` tables; user profiles remain read-only inputs.
