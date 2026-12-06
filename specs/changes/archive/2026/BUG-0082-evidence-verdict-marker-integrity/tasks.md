---
change_id: BUG-0082
artifact: tasks
status: archived
updated: 2026-12-06
---

# Tasks — BUG-0082 evidence verdict/marker integrity

| ID | Task | work_type | Status | Wave |
| --- | --- | --- | --- | --- |
| T-0082-001 | Write L2 active delta artifacts | sdd-evidence | done | spec |
| T-0082-002 | RED domain tests: reject, per-unit verdict, and replace preserve retraction records for flag-only removed credits | unit-test | done | domain |
| T-0082-003 | RED integration tests: 49-distinct-upload approval commits; stranded marker on removed credit does not block submit; write+marker cancellation keeps write error | integration-test | done | infra |
| T-0082-004 | GREEN domain: `retract` helper + migration in `applyVerdict`, `Reject`, `ReplaceEvidence` | production | done | domain |
| T-0082-005 | GREEN infra: skip removed credits in marker checks; omit marker checks on `SaveApproved`; region-separated cancellation classification | production | done | infra |
| T-0082-006 | Run focused + neighboring unit/integration suites, build, vet; record evidence | verification | done | verify |
| T-0082-007 | Security gate (read-path authorization finding), cleanup, `validate-sdd-change.sh`, final human review | final-gate | done | final |

## Requirement to Test to Production Map

- `SCN-MCF-RETRACT-VERDICT-DURABLE` → domain unit tests in
  `tests/unit/missions/domain/` (reject, verdict, replace) →
  `internal/missions/domain/mission_contract_review.go` +
  `mission_contract_evidence.go`.
- `SCN-MCF-APPROVAL-SCALE` →
  `TestContractStore_SaveApproved...` regression in
  `tests/integration/infrastructure/dynamodb/` →
  `internal/missions/infrastructure/dynamodb/contract_store_review.go` +
  `contract_store_adjudication_fence.go`.
- `SCN-MCF-MARKER-REMOVED-SKIP` → stranded-marker submit/replace
  integration test → `contract_store_evidence_removal.go`.
- `SCN-MCF-TX-ERROR-SEPARATION` → combined-cancellation integration test →
  `contract_store_adjudication_fence.go` + `contract_store_condition.go`.

## Gates and evidence

- Gate 1 plan approval: approved by user 2026-12-06 for the four PR #17
  review findings on `feature/CHG-0080-remove-mission-evidence`, including
  test plan, fix scope, verification, and push to the same branch.
- Gate 3: passed 2026-12-06 — classified RED recorded: domain tests failed
  on lost retraction records (`EvidenceRemoved` false after
  reject/verdict/replace); integration tests failed with
  `ValidationException: Member must have length less than or equal to 100`
  (49-credit approval), `EVIDENCE_MEDIA_INVALID` (stranded marker on
  removed credit), and `EVIDENCE_MEDIA_INVALID` instead of
  `ErrContractWriteConflict` (combined cancellation). Production unchanged
  at RED; GREEN passes all focused tests plus full unit suite and the
  `tests/integration/infrastructure/dynamodb` package.
