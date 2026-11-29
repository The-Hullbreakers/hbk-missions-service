---
change_id: CHG-0067
title: Run the mid-season preview calendar regression in integration CI
status: archived
risk: L2
context_scope: none
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
change_path: specs/changes/archive/2026/CHG-0067-preview-calendar-ci/
primary_workflow: WORKFLOW-COMMON_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
execution: sequential
verified_at: 2026-11-29
source_revision: 8d324af
validation_status: passed
---

# CHG-0067 — Preview calendar CI regression

## User story

US-0067-001: As a maintainer, I want the integration CI job to seed and run the
named mid-season preview calendar regression against an isolated DynamoDB Local,
so the BUG-0066 behavior cannot silently regress.

## Scope and decision

- Add `tools/test-mid-season-preview.sh`: loopback-only guarded runner that seeds
  `hbk-users` with three active users, applies the mid-season preview via the real
  seeder, then runs `TestMidSeasonPreviewCalendar` with
  `PREVIEW_TEST_DYNAMODB_ENDPOINT` and greps for the named PASS.
- Add one step `Test mid-season preview calendar` to the existing
  `integration-tests` job in `.github/workflows/ci-cd.yml`, after the catalog
  test and before `Stop DynamoDB Local` (reuses the running local DynamoDB and
  the already-set-up Python; the runner ships the AWS CLI).
- Extend `tools/test-workflow-contract.sh` so the contract fails when the named
  regression step is missing — executed as this change's RED.
- Retrospective domain verification: append
  `TestSeason_PreviewEndDoesNotTriggerRecurringLifecycle` to
  `tests/unit/missions/domain/season_schedule_transitions_test.go` and record
  the historical Gate 3-DOMAIN omission honestly in archived BUG-0066 tasks.md —
  without claiming it was cured historically.
- `canonical_action: not_affected` — REQ-SCC-019 behavior/contract unchanged;
  CI evidence only. The credential constant alignment in the seeder is tooling
  behavior of the local preview loader, not service behavior.

## Risk, gates, and rollback

L2: CI/tooling change touching the local test boundary; no service production,
auth, route, dependency or shared-data change. Security role: `none`.

Gate 1: complete plan approved by user (`si`, 2026-11-28), including the real CI
regression and the retrospective domain verification with honest Gate 3-DOMAIN
recording. Gate 3-BOUNDARY recorded after workflow-contract RED. Final human
review pending before archival.

Rollback = remove the workflow step, runner script and contract check; the named
integration test itself is unchanged.

## Follow-up corrections

- RED proof (2026-11-28): injecting `if: ${{ false }}` into the named step still
  produced "Workflow contract OK" before the guard was strengthened. The contract
  now rejects any `if:` or `uses:` inside that step block.
- Credential mode: the seeder, runner, Go test client and local service binary now share the fixed
  `test`/`test` local pair, so file-backed DynamoDB instances without `-sharedDb`
  read the same rows (single credential partition). Files added to scope:
  `scripts/seed_season_scenarios.py` (credential constant), `docs/LOCAL-SEASON-PREVIEWS.md`.


- RED (2026-11-28): `bash tools/test-workflow-contract.sh` — exit 1, "CONTRACT
  FAIL: integration-tests does not run the seeded mid-season calendar
  regression". Scoped Gate 3-BOUNDARY recorded PASS: boundary is CI/tooling;
  intended failure matched before edits.
- GREEN (2026-11-28): named step added to `integration-tests`; runner script
  added; `bash tools/test-workflow-contract.sh` — "Workflow contract OK".
- Runner guards: `bash -n` clean; `bash tools/test-mid-season-preview.sh
  https://example.com:18000` — exit 2 "Expected an HTTP loopback endpoint",
  zero writes (endpoint regex runs before any AWS call).
- Real isolated run (2026-11-28): owned container `hbk-bug0067-dynamo`
  (`amazon/dynamodb-local:2.2.1`, in-memory, ephemeral 127.0.0.1:60948) —
  `bash tools/test-mid-season-preview.sh http://127.0.0.1:60948` seeded
  hbk-users + applied mid-season preview (135 rows + calendar), then
  `--- PASS: TestMidSeasonPreviewCalendar` with 7/7 subtests; script exit 0;
  container stopped via trap (`--rm`, verified absent).
- Retrospective domain verification: `go test -v ./tests/unit/missions/domain
  -run '^TestSeason_(PreviewEndDoesNotTriggerRecurringLifecycle|
  ShouldFreeze_AtActiveWindowEnd|ShouldFinalize_AtOffSeasonEnd|
  NextScheduledSeason)$' -count=1` — 4/4 PASS; honest omission note appended to
  archived BUG-0066 tasks.md (records it was never run, not cured historically).
- `git diff --check` clean; catalog validator
  `agent-rules/tools/validate-sdd-change.sh --risk L2 --files <9 scoped paths>`
  — PASS. Repo Go Docker gate not run (prohibited).
- Independent security review: no blockers. The integration job keeps its
  read-only token, uses dummy credentials and a loopback database, and does not
  change deploy jobs or permissions. Security role: `none` (no changed trust
  boundary). `coverage_scope: none` — no service production change.
