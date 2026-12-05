---
change_id: BUG-0079
artifact: tasks
status: active
updated: 2026-12-05
---

# Tasks — Route evidence media grants through a configurable public endpoint

| ID | Task | work_type | Status | Wave |
| --- | --- | --- | --- | --- |
| T-0079-001 | Write L2 active delta artifacts | sdd-evidence | done | spec |
| T-0079-002 | Add RED unit test proving grants honor `S3_PRESIGN_ENDPOINT_URL` | unit-test | done | app |
| T-0079-003 | Implement presign-endpoint override in s3 adapter and wire `cmd` entrypoints | production | done | app |
| T-0079-004 | Run GREEN unit tests plus affected integration scope | verification | done | verify |
| T-0079-005 | Run cleanup, coverage, security/PR review triggers, and final human review | final-gate | pending | final |

## Requirement to Test to Production Map

- `REQ-MCF-028` / `SCN-MCF-PRESIGN-PUBLIC-ENDPOINT` →
  `TEST-PRESIGN-PUBLIC-ENDPOINT-001` (unit, `tests/unit/missions/infrastructure/s3/`)
  → `internal/missions/infrastructure/s3/evidence_store.go` +
  `internal/missions/infrastructure/s3/s3_client.go` → `cmd/hbk-missions-service/main.go`
  and `cmd/lambda/main.go` read `S3_PRESIGN_ENDPOINT_URL`.
- `SCN-MCF-PRESIGN-DEFAULT-ENDPOINT` → same test's default-path assertion.

## Gates and evidence

- Gate 1 plan approval: approved by the user on 2026-12-05 for the complete
  portfolio plan (this repository plus `hbk-shared-infrastructure`), including
  test plan, implementation boundary, verification, and final review.
- Gate 3-APPLICATION: passed 2026-12-05 — classified RED
  (`undefined: infras3.NewEvidenceStoreForPresignEndpoint`, build failure on
  the new contract) recorded in `evidence/test-evidence.txt`; GREEN unit and
  localstack-backed S3 integration tests pass.
