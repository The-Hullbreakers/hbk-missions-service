---
change_id: CHG-0068
artifact: design
status: implemented
updated: 2026-11-29
---

# Design — Backfill loader hardening and catalog CI coverage

## Domain Model And Business Policy

Bounded context: mission-board catalog tooling — the offline, local-only
translation backfill and the seed catalog verification pipeline. This is not
the deployed missions service; no request ever reaches Lambda.

Ubiquitous language: *reviewed translation manifest* (a curated English
sidecar), *local backfill* (the offline publisher bounded to loopback
DynamoDB), *allowlisted legacy manifest* (one of the nine racing/PvP files the
backfill owns), *seed unit suite* (the Python tests under `tests/unit/seeds`).

- domain: not_affected
- application: not_affected
- boundary: affected
- infrastructure: affected
- interface: not_affected
- composition: not_affected

domain_not_affected_reason: tooling-only validation and CI discovery; no
domain policy, invariant, aggregate, value object, or domain event is
involved, and no canonical requirement changes.

## Boundary (CLI contract and CI workflow)

- The observable contract of `cmd/local-translation-backfill` changes in one
  failure mode only: a non-regular file at an allowlisted path now produces a
  validation error instead of blocking forever on open. Successful backfill
  behavior — exactly the nine legacy manifests, same 36 records — is
  unchanged, as the existing loopback publication suite proves.
- The CI workflow change is additive: one step in the existing `unit-tests`
  job. No permissions, secrets, environments, deploy gating, or job
  dependencies change; pull-request code still receives no deployment
  credentials.

## Infrastructure (reviewed translation manifest loader)

- `LoadLocalBackfillTranslationManifests` stats each allowlisted path with
  `os.Lstat` and rejects non-regular files before any open, mirroring the
  regular-file validation `LoadReviewedTranslationManifests` already applies
  to directory entries. `Lstat` (not `Stat`) keeps the validation consistent
  with the sibling loader, where a symlinked entry is not a regular file.
- Validation happens before opening, so a named pipe can never block the
  command; the test bounds the wait at 300 ms and fails on timeout.

## Test strategy

- TEST-0068-001 → SCN-0068-001:
  `TestLocalBackfillManifestsRejectNonRegularAllowlistedFile` creates all nine
  legacy fixtures, replaces one with a named pipe, and requires a validation
  error within 300 ms — red-before-green because the pre-fix loader blocked.
- TEST-0068-002 → SCN-0068-002: `tools/test-workflow-contract.sh` requires
  `discover -s tests/unit/seeds` in the workflow; the exact CI command
  `python3 -m unittest discover -s tests/unit/seeds -v` passes 45 tests
  locally, including `TeamMissionCatalogTest`.
- Existing evidence preserved: the five-case loopback publication suite still
  passes against DynamoDB Local with the TEAM sidecar present.

## Verification commands

- `go test ./tests/unit/missions/infrastructure/dynamodb -run TestLocalBackfill -count=1`
- `bash tools/test-workflow-contract.sh`
- `python3 -B -m unittest discover -s tests/unit/seeds -v`
- `DYNAMODB_SEED_TEST_ENDPOINT=http://localhost:18000 python3 -B tests/integration/infrastructure/dynamodb/test_local_translation_publish.py -v`
- `go vet ./...`, `gofmt -l .`, `git diff --check`
