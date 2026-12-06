---
change_id: BUG-0081
artifact: verification
status: active
updated: 2026-12-06
---

# Verification — BUG-0081

Evidence is appended per task. Commands are run from the repository root of
`/Users/chiro/Projects/HBK/hbk-missions-service-chg-0080`.

## Executed checks

### Gate 3-DOMAIN / Gate 3-APPLICATION — 2026-12-06 — passed

- Scope: `mission-contract-fulfillment` domain + application partitions.
- RED evidence: `evidence/t1-t2-domain-red.txt` (missing
  `ReplaceEvidence`, `RetractedEvidence`, `RestoreRetractedEvidence`),
  `evidence/t3-t5-application-red.txt` (missing `NewReplaceEvidenceHandler`,
  new `NewRemoveEvidenceHandler` signature, `ErrContractWriteConflict`).
- Level rationale: domain tests drive the aggregate directly; application
  tests use hand-written doubles for outgoing ports only (no assertions or
  business rules inside doubles). Compile-level RED matches the approved
  plan for new API surface (precedent: BUG-0077 `SaveRejected`).
- Mapped production files authorized for GREEN: `internal/missions/domain/
  mission_contract*.go`, `errors.go`; `internal/missions/application/
  remove_evidence.go`, `evidence_media_ports.go`, `submit_contract.go`,
  `confirm_objective.go`, new `evidence_replace.go`.
- No production code changed before RED; manual QA not used as evidence.

(pending)

### Gate 3-BOUNDARY — 2026-12-06 — passed

- Scope: DynamoDB persistence, HTTP boundary, composition E2E, S3/template.
- RED evidence: `evidence/t7-t11-boundary-red.txt` — compile-level absences
  (`MarkRetracted`, `SaveEvidenceRemoval`, `NewRemoveEvidenceHandler`
  arity), composition E2E `405` on the missing replace route, and the
  gateway contract test failing on missing `NoncurrentVersionExpiration`.
  Captured by reverting production files only (tests/specs untouched).
- Mapped production authorized: `internal/missions/infrastructure/
  dynamodb/contract_store*.go`, `contract_item.go`, `contract_store_mapping.go`,
  `internal/missions/interface/http/evidence_replace.go`, `errors.go`,
  `composition/server.go`, `template.yaml`.

### GREEN — 2026-12-06 — passed

- `go test ./tests/unit/...` — all packages ok.
- `go test -count=1 -p=1 ./tests/integration/infrastructure/dynamodb` — ok (128s).
- `go test -count=1 -tags=integration -p=1 ./tests/integration/http
  ./tests/integration/composition ./tests/integration/infrastructure/s3` — ok.
- `bash tools/test-workflow-contract.sh` — "Gateway route contract OK",
  "Workflow contract OK".
- Regression repaired during GREEN: legacy rows lacking `Revision` tolerate
  the fence (`attribute_not_exists(#revision)` branch); all whole-Put writers
  map contract-put conditional failure to `ErrContractWriteConflict`.

### BLUE — 2026-12-06 — in progress

- File-size inventory: every changed Go/test/script file < 150 lines;
  oversized files split (`contract_store_save.go`,
  `mission_contract_revision.go`, `contract_store_evidence_removal.go`,
  `evidence_remove_unstaged_test.go`, `evidence_replace_rejections_test.go`,
  `contract_evidence_retraction_test.go`, `contract_retraction_durability_test.go`,
  `evidence_replace_rejections_test.go` http). `template.yaml` remains a
  pre-existing 476-line SAM template (was 468 at HEAD; +8 for the route and
  lifecycle rule) — pre-existing violation, out of refactor scope.
- `gofmt -l` clean; `go vet ./...` clean.

### Mutation gate (L3, `-overlay` probes per CHG-0063/0078/0080 practice) — 2026-12-06 — 5/5 killed

- m1 `EvidenceRemoved` ignores durable set → killed by
  `SurvivesRejection`, `RestoredContractStaysRetracted`.
- m2 `ReplaceEvidence` accepts live media → killed by
  `RejectsNonRetractedTargets`.
- m3 `RemoveEvidence` skips retraction record → killed by
  `SurvivesRejection`, `RestoredContractStaysRetracted`.
- m4 unstaged path skips `MarkRetracted` → killed by
  `DeletesUnstagedUpload`, `UnstagedDeleteFailurePropagates`,
  `UnstagedWithdrawsWhenCreditAppears`.
- m5 `wholeContractCondition` drops `revisionMatch` → killed by
  `StaleSubmitSaveConflictsWithCommittedRemoval`,
  `StaleConfirmSaveConflictsWithCommittedRemoval`.

### Risk gates — 2026-12-06 — in progress

- Mutation: 5/5 `-overlay` mutants killed (see above).
- `tools/validate-sdd-change.sh` (gofmt, vet, unit, integration, race,
  coverage >=90%): **passed** on isolated ports 18090/14590 (defaults held
  by leftover CHG-0080 QA containers). Project coverage **90.00%**
  (4420/4911); domain 95.27%, application 92.06%, dynamodb 87.30%.
- `portfolio-security` independent review: launched on the working diff.
- Critical E2E: composition journeys `TestEvidenceRemoveJourney_EndToEnd`
  and `TestEvidenceReplaceJourney_EndToEnd` pass (real handlers + fakes at
  the outer boundary per repo convention).

### Coverage gate — 2026-12-06 — passed (90.02%)

- First run: 89.37% — new retry/error branches were under-covered.
  Added edge tests (`confirm_objective_retry_test.go`,
  `evidence_replace_retry_test.go`, `evidence_replace_edges_test.go`,
  `evidence_remove_edges_test.go`, http 400/401 boundary tests).
- Security-review MEDIUM fixed in the same pass: failed
  `WithdrawRetracted` now propagates for caller retry instead of leaving
  a silent permanent tombstone.
- Final scoped run: project **90.02%** (4421/4911); domain 95.27%,
  application 92.06%, dynamodb 87.36%. Full `validate-sdd-change.sh`
  re-run in progress for the gofmt/vet/unit/integration/race record.

### Independent review (portfolio-pr-reviewer) — 2026-12-06 — PASS-with-findings, Medium fixed

Reviewer verified the revision fence on every whole-contract Put, the
mark-before-reread tombstone protocol (including transact index arithmetic),
authz/tenant isolation on the replace route, Clean Architecture ports, and
re-ran focused unit + DynamoDB/HTTP/composition evidence — all consistent
with the claimed gates. Verdict: PASS-with-findings; no Critical/High.

Findings and dispositions:

- **Medium — retracted-media cleanup dead end (FIXED):** a repeat DELETE on
  media whose only referencing credits are already `Removed` withdrew the
  tombstone and returned `EVIDENCE_MEDIA_INVALID`, so a blob whose original
  best-effort delete failed could linger with no programmatic remedy.
  `deleteUnstaged` (now `remove_evidence_unstaged.go`) skips `Removed`
  credits in the live-reference scan; when every reference is retracted it
  withdraws the marker (removed credits still carry the URI — a lingering
  tombstone would conflict every later credit-bearing write) and deletes
  the blob. New evidence: `TEST-0081-APP-008` unit (journal order
  mark→withdraw→delete), `TEST-0081-HTTP-001` boundary (204 + blob gone),
  `TEST-0081-E2E-002` composition journey (armed delete failure → retry →
  204, blob gone, `EVIDENCE_OBJECT` tombstone absent, replace+submit
  succeed). `blobStoreFake` gained `deleteFailures` injection.
- **Low — reviewer read path ignores the object tombstone:** accepted
  residual — the marker is a write fence; the read path already denies via
  the retraction set + credit flags, and a failed delete propagates for
  retry. Window is narrow and documented.
- **Low — `ErrContractWriteConflict` maps to 422 `CONTRACT_STATE_INVALID`:**
  consistent with existing error mapping; non-blocking.
- **Low — permanent tombstones, no TTL:** already documented in
  security-review/rollout as accepted follow-up.

Post-fix gates: unit suite green; focused http + composition evidence green
against DynamoDB-local; `gofmt`/`go vet` clean; all touched files <150
lines (`remove_evidence.go` split into `remove_evidence.go` +
`remove_evidence_unstaged.go`; unstaged tests split likewise). Full `validate-sdd-change.sh` re-run on isolated ports 18090/14590:
**passed** — gofmt/vet/unit/integration/race clean, project coverage
**90.02%** (4428/4919); domain 95.17%, application 92.02%, dynamodb 87.36%.
