---
change_id: CHG-0068
title: Harden the local backfill loader and run the seed unit suite in CI
status: archived
risk: L2
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/mission-board/spec.md
execution_mode: sequential
primary_workflow: WORKFLOW-COMMON_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
archive_path: specs/changes/archive/2026/CHG-0068-backfill-catalog-ci-hardening/
verified_at: 2026-11-30
source_revision: 5b21aec (merged via PR #5, merge commit 59eb399)
context_scope: none
---

# CHG-0068 — Backfill loader hardening and catalog CI coverage

## User story

US-0068-001: As a maintainer, I want the offline translation backfill to reject
non-regular manifest files and the TEAM catalog tests to run in CI, so the
recovery corrections delivered with CHG-0064 cannot silently regress or hang
the local tooling.

## Origin and approval

Devin Review of PR #5 (CHG-0064 recovery) found four gaps: missing regular-file
validation in `LoadLocalBackfillTranslationManifests`, plan approval never
recorded for the first backfill guard, a PR description that omitted the
backfill scope, and `TeamMissionCatalogTest` absent from CI discovery.

Gate 1: the complete corrective plan — regular-file validation, CI seed-suite
discovery plus its workflow-contract expectation, PR description correction,
and this evidence — was explicitly approved by the requester on 2026-11-29
before any spec writes or RED of this round. The same approval retroactively
authorizes keeping the first backfill guard delivered inside the CHG-0064
recovery, which is recorded honestly in that archive instead of rewriting its
history.

## Scope

- `internal/missions/infrastructure/dynamodb/reviewed_translation_manifest.go`:
  validate each allowlisted backfill path is a regular file before opening.
- `tests/unit/missions/infrastructure/dynamodb/reviewed_manifest_local_backfill_test.go`:
  named-pipe rejection test plus shared fixture extraction (BLUE).
- `.github/workflows/ci-cd.yml`: one added step in the existing `unit-tests`
  job running `python3 -m unittest discover -s tests/unit/seeds -v`.
- `tools/test-workflow-contract.sh`: contract expectation for that discovery.
- PR #5 description corrected to declare the explicit nine-filename legacy
  backfill contract and the CI change.
- No API, domain, application, deployed-Lambda, seed-script, IAM, permission,
  secret, dependency, or deploy-behavior changes.

## Risk, gates, and rollback

L2: infrastructure production plus CI workflow, inferred by path rules; no
auth, tenant, secret, or public-boundary change. Security role: `none` for the
loader; scoped CI review recorded in tasks — the new step runs inside the
existing `unit-tests` job under `permissions: contents: read` with
`persist-credentials: false` and introduces no credentials, network egress, or
deploy capability.

Rollback = remove the validation, the CI step, and the contract expectation;
the CHG-0064 catalog is unaffected.

## Gates

- Gate 1: approved 2026-11-29 (above).
- Gate 3-BOUNDARY: recorded in tasks.md after each RED.
- Final human review: approved — the requester merged PR #5 on 2026-11-30;
  consolidated and archived via PR #6.

## Final review

All CI checks passed on head 5b21aec and the requester merged PR #5 on
2026-11-30; that merge is the final human review approving consolidation.
The independent portfolio-security review requested per repository routing
could not start because its model hit the rate limit; the requester reviewed
the pending state and merged, accepting that residual. No canonical
capability changes (`canonical_action: not_affected`); the spec index records
the archive only.
