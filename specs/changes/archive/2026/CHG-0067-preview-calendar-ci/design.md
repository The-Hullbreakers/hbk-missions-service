---
change_id: CHG-0067
artifact: design
status: archived
updated: 2026-11-28
---

# Design — Preview calendar CI regression

## Domain / Application

- Retrospective only: the new domain unit test documents that a nil-Schedule
  season with `PreviewEndsAt` never reaches `ShouldFreeze`, `ShouldFinalize` or
  `SuccessorPending`. No domain code changes; `development_layer: domain` for
  the test only.

## Boundary (CI/tooling)

- The runner enforces the same loopback-only convention as the seeder and seeds
  an isolated `hbk-users` + preview table; the AWS CLI `create-table` fails on an
  already-seeded database, so the script refuses before writes there.
- The workflow step runs after the catalog integration test so Python and the
  local DynamoDB container are already up; it passes the job's own
  `http://127.0.0.1:18000` endpoint explicitly.

## Test strategy

- TEST-0067-001: workflow-contract RED asserting the named step's presence.
- TEST-0067-002: runner guards — `bash -n`, non-loopback rejection without writes.
- TEST-0067-003: real isolated run against an owned ephemeral DynamoDB container,
  asserting the named PASS line.
- TEST-0067-004: retrospective domain test plus existing scheduled-season
  eligibility checks (unchanged behavior documented).
