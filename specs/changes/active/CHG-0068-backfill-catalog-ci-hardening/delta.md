---
change_id: CHG-0068
artifact: delta
status: implemented
updated: 2026-11-29
---

# Delta — Backfill loader hardening and catalog CI coverage

## What Is Changing

### Local tooling and CI (non-canonical, operational)

- `LoadLocalBackfillTranslationManifests` now `Lstat`s each of the nine
  allowlisted legacy manifest paths and fails with
  `translation manifest is not a regular file: <name>` before opening, so a
  named pipe or other non-regular file can no longer block the offline
  backfill. Missing files already failed at open; the error now also covers
  the stat step. No deployed-service behavior changes: the loader is only used
  by the local-only `cmd/local-translation-backfill` utility.
- The `unit-tests` CI job gains one step,
  `python3 -m unittest discover -s tests/unit/seeds -v`, so the 45 Python seed
  unit tests — including `TeamMissionCatalogTest` with the six bilingual TEAM
  offers, their merit totals, and production rejection — run on every pull
  request. `tools/test-workflow-contract.sh` fails when the discovery command
  is missing from the workflow.
- PR #5's description is corrected to declare the explicit nine-filename
  legacy backfill contract: rebundling the same 36 records under different
  file names no longer satisfies the backfill, which is intentional.

## MODIFIED

None — `canonical_action: not_affected`. No canonical requirement text
changes; the mission-board capability spec is unchanged.

## BDD Scenarios

### SCN-0068-001 — Non-regular allowlisted manifest is rejected

Given a named pipe at an allowlisted backfill manifest path, when the offline
backfill loads reviewed translations, then it returns a validation error
within a bounded time instead of blocking on the pipe.

### SCN-0068-002 — CI discovers the Python seed unit suite

Given a pull request, when the unit-tests job runs, then it executes
`python3 -m unittest discover -s tests/unit/seeds -v`, which discovers and
runs `TeamMissionCatalogTest` and the other seed unit tests.

## HTTP Boundary Changes

- None.

## Error Vocabulary

- Loader validation message (local tooling only, not an API code):
  `translation manifest is not a regular file: <name>`.
