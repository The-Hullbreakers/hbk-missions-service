---
change_id: CHG-0067
artifact: delta
status: archived
updated: 2026-11-28
---

# Delta — Preview calendar CI regression

## What is changing

- `.github/workflows/ci-cd.yml`: one named step in `integration-tests` runs
  `bash tools/test-mid-season-preview.sh http://127.0.0.1:18000` before
  `Stop DynamoDB Local`.
- `tools/test-mid-season-preview.sh` (new): loopback endpoint guard
  (`http://127.0.0.1:<port>` only), dummy credentials, creates `hbk-users` with
  three active users — intentionally refusing on an already-seeded database —
  runs the real seeder with `--apply`, then executes the named Go integration
  test and requires `--- PASS: TestMidSeasonPreviewCalendar`.
- `tools/test-workflow-contract.sh`: asserts the named step exists inside the
  `integration-tests` job.
- `tests/unit/missions/domain/season_schedule_transitions_test.go` (or a split
  sibling if it exceeds 149 lines): retrospective domain regression proving the
  display-only preview end cannot trigger freeze/finalize/successor.
- Archived BUG-0066 `tasks.md`: honest retrospective note on the omitted
  Gate 3-DOMAIN.

## MODIFIED

None — `canonical_action: not_affected`. No contract, behavior or requirement
changes.

## BDD scenarios

- SCN-0067-001: Given the integration CI job runs, when the seeded preview load
  completes, then the named mid-season calendar regression executes and must
  report PASS for the job to succeed.
- SCN-0067-002: Given a non-loopback endpoint argument, when the runner is
  invoked, then it exits before any write.
