---
change_id: BUG-0081
artifact: tasks
status: active
updated: 2026-12-06
---

# Tasks — BUG-0081

> Inside-out, sequential. Every regression partition must produce actual RED
> evidence on the pre-fix code before its mapped production edit. Evidence is
> stored under `evidence/`; Gate 3 reviews are scoped to the mapped tests and
> production files.

## Wave 1 — Domain/Application RED

- [x] **T-1 — Domain RED: retraction survives adjudication.**
  Outcome: `tests/unit/missions/domain/contract_evidence_remove_test.go`
  (extend) proves a URI flagged by `RemoveEvidence` still resolves
  `EvidenceRemoved == true` after `Approve`/`Reject`/`ApproveWithVerdict`
  drains `pendingCredits`, and `confirm` of that URI still fails
  `ErrEvidenceMediaInvalid` on a terminal contract snapshot. Command:
  `go test -count=1 ./tests/unit/missions/domain -run '^TestRemoveEvidence_(SurvivesAdjudication|StaysIneligibleAfterVerdict)'`.
  Expected RED: `EvidenceRemoved` false after verdict (pending credits
  drained). Maps to `mission_contract_evidence.go`, `mission_contract.go`,
  `mission_contract_review.go`.
- [x] **T-2 — Domain RED: replacement attach.**
  Outcome: new `tests/unit/missions/domain/contract_evidence_replace_test.go`
  proves `ReplaceEvidence` swaps `MediaURI` and clears `Removed` on the
  existing staged credit without touching `confirmedUnits`, phase, or unit
  limits; rejects live-media, unknown-unit, terminal-state, empty, and
  already-retracted target URIs. Command:
  `go test -count=1 ./tests/unit/missions/domain -run '^TestReplaceEvidence_'`.
  Expected RED: compile failure on missing method, then behavioral failure.
  Maps to `mission_contract_evidence.go` (or new file), `errors.go`.
- [x] **T-3 — Application RED: replace handler orchestration.**
  Outcome: `tests/unit/missions/application/evidence_replace_test.go` proves
  the handler authorizes via `canAdjudicate`, validates contract-owned
  existing media, calls `ReplaceEvidence`, and saves once — including the
  reload-on-conflict path. Command:
  `go test -count=1 ./tests/unit/missions/application -run '^TestReplaceEvidence'`.
  Expected RED: compile failure on missing handler/port. Maps to
  `application/evidence_replace.go`, `evidence_media_ports.go`, doubles.
- [x] **T-4 — Application RED: removal uses the focused write and marker
  protocol.**
  Outcome: `tests/unit/missions/application/evidence_remove_test.go` extended
  proves (a) staged removal calls `SaveEvidenceRemoval` (not `Save`),
  (b) unstaged deletion marks the object retracted, re-reads consistently,
  withdraws and aborts when a credit references the URI, and deletes only
  when none does. Command:
  `go test -count=1 ./tests/unit/missions/application -run '^TestRemoveEvidence_'`.
  Expected RED: compile/behavioral failure on missing port and protocol.
  Maps to `remove_evidence.go`, `evidence_media_ports.go`.
- [x] **T-5 — Application RED: submit reloads and re-evaluates on conflict.**
  Outcome: `tests/unit/missions/application/contract_submit_test.go`
  extended proves a `ErrContractWriteConflict` from `Save` triggers one
  consistent reload and a second `Submit` evaluation — resolving
  `EVIDENCE_REQUIRED` when the fresh state has no live media. Command:
  `go test -count=1 ./tests/unit/missions/application -run '^TestSubmitContract_.*(Conflict|Reload|Stale)'`.
  Expected RED: conflict surfaces raw. Maps to `submit_contract.go`.
- [x] **T-6 — Domain/Application GREEN/BLUE wave 1.** Implement T-1..T-5
  production changes only in mapped files; update hand-written doubles.
  Composition may fail on missing infrastructure methods until Wave 3.
  Commands: focused tests plus `go test -count=1 ./tests/unit/missions/domain`
  and `go test -count=1 ./tests/unit/missions/application`.

## Wave 2 — Boundary RED

- [x] **T-7 — Infrastructure RED: revision fence on whole-contract writes.**
  New `tests/integration/infrastructure/dynamodb/contract_revision_fence_test.go`:
  (a) submit snapshot then committed removal then stale submit `Save`
  conflicts and stored flags survive; (b) confirm snapshot then committed
  removal then stale confirm `Save` conflicts; (c) stale departure/verdict
  puts conflict the same way. Command:
  `go test -count=1 ./tests/integration/infrastructure/dynamodb -run '^TestContractStore_.*Revision'`.
  Expected RED: compile failure on `RestoreRevision`/conflict mapping, then
  behavioral overwrite. Maps to `contract_item.go`, `contract_store_mapping.go`,
  `contract_store*.go` condition helpers, `domain/errors.go`.
- [x] **T-8 — Infrastructure RED: focused removal write bypasses season
  fence.**
  New test seeds a finalized season + `IN_PROGRESS` contract with pending
  credits; `SaveEvidenceRemoval` commits flag changes while an ordinary
  credit-bearing `Save` on the same contract still conflicts with the
  season fence. Command:
  `go test -count=1 ./tests/integration/infrastructure/dynamodb -run '^TestContractStore_SaveEvidenceRemoval'`.
  Expected RED: compile failure on missing method. Maps to new
  `contract_store_evidence_removal.go`.
- [x] **T-9 — Infrastructure RED: tombstone vs. staging atomicity.**
  New `contract_evidence_tombstone_test.go`: mark-then-`Save` of a contract
  whose pending credit references the URI conflicts; staging-then-mark
  leaves the marker withdrawable and the blob kept per protocol; unstaged
  mark+delete leaves a durable `EVIDENCE_OBJECT` item. Command:
  `go test -count=1 ./tests/integration/infrastructure/dynamodb -run '^TestContractStore_.*(Tombstone|RetractionMarker)'`.
  Expected RED: compile failure on missing marker API. Maps to
  `contract_store.go` (`saveCreditBearing`), new marker adapter.
- [x] **T-10 — Public-boundary RED: replace route.**
  `tests/integration/http/` (or composition) proves
  `POST .../evidence/replace` returns `200` with the updated credit for an
  authorized caller on a retracted unit, `422 EVIDENCE_MEDIA_INVALID` for
  live/unknown units and retracted targets, `403` for outsiders. Command:
  `go test -count=1 ./tests/integration/http -run '^TestEvidenceReplace'`.
  Expected RED: route missing (`404`). Maps to `interface/http/`,
  `composition/server.go`.
- [x] **T-11 — Infrastructure RED: noncurrent version expiry.**
  Extend `tests/integration/infrastructure/s3/evidence_store_test.go`:
  with versioning enabled, `Delete` leaves the bucket lifecycle carrying
  bounded `NoncurrentVersionExpiration` and version inspection (not only
  `HeadObject`) is asserted. `template.yaml` change is verified by the
  deployment-template contract test if one exists, else documented manual
  check. Command:
  `go test -count=1 ./tests/integration/infrastructure/s3 -run '^TestEvidenceStore_Delete'`.
  Expected RED: lifecycle assertion fails pre-change. Maps to `template.yaml`,
  test only (no production Go change expected).
- [x] **T-12 — Scoped Gate 3-BOUNDARY.** Review T-7..T-11 RED evidence
  before outer production edits.

## Wave 3 — Infrastructure/Interface/Composition GREEN

- [x] **T-13 — Persistence GREEN: revision fence everywhere.** Implement
  `Revision` attribute plumbing, `revisionMatch`, `ErrContractWriteConflict`
  mapping on every contract `Put`, marker `ConditionCheck`s in
  `saveCreditBearing`, and the `EVIDENCE_OBJECT` marker adapter. Run T-7,
  T-9 plus neighboring store integration tests.
- [x] **T-14 — Persistence GREEN: focused removal write.** Implement
  `SaveEvidenceRemoval` `UpdateItem`; run T-8 plus removal/dispute/
  departure neighbors.
- [x] **T-15 — Application/Interface GREEN: replace + retry.** Implement
  `ReplaceEvidenceHandler`, route, composition wiring, conflict-reload
  retries in submit/confirm/remove/replace. Run T-3, T-4, T-5, T-10 plus
  unit/application suites.
- [x] **T-16 — Composition E2E.** Extend
  `tests/integration/composition/evidence_remove_e2e_test.go` through
  replace → submit on the one-unit journey; add stale-ordering coverage
  where feasible. Record critical-E2E evidence.

## Wave 4 — BLUE And Risk Gates

- [x] **T-17 — BLUE/cleanup.** File-size inventory (<150 lines), gofmt/vet,
  Clean Architecture check, compact helpers, no implementation-mirroring
  tests, while green.
- [x] **T-18 — Risk gates.** (portfolio-pr-reviewer deferred to final review) Documentation gate, coverage (>=90% scoped),
  mutation (L3), security gate + `portfolio-security`, critical E2E,
  `tools/validate-sdd-change.sh`, independent `portfolio-pr-reviewer`.
  Record commands/results in `verification.md`/`security-review.md`.
- [x] **T-18b — Review remediation (portfolio-pr-reviewer Medium).**
  Repeat DELETE on media referenced only by `Removed` credits now
  withdraws the tombstone and deletes the blob instead of dead-ending;
  `TEST-0081-APP-008` + `TEST-0081-HTTP-001` + `TEST-0081-E2E-002` cover
  mark→withdraw→delete ordering, the 204 boundary, and tombstone absence
  with replace→submit recovery. Files split under 150 lines.
- [ ] **T-19 — Final review, consolidation, archive, PR update.** One final
  human review of backend + frontend evidence, then canonical merge,
  `specs/index.md` update, archive, push, PR #17 update.
