---
change_id: BUG-0077
artifact: tasks
status: implemented
updated: 2026-12-05
---

# Tasks — BUG-0077

> Inside-out, sequential. Every regression partition must produce actual RED
> evidence on the pre-fix code before its mapped production edit. Evidence is
> stored under `evidence/`; Gate 3 reviews are scoped to the mapped tests and
> production files.

## Wave 1 — Application/Domain RED

- [x] **T-1 — Application RED: rejection uses the focused verdict write.**
  Outcome: `tests/unit/missions/application/contract_reject_test.go` fails
  because a rejecting handler never calls `SaveRejected` on the supplied
  focused writer. Command: `go test -count=1 ./tests/unit/missions/application -run '^TestRejectContract_UsesFocusedRejectionWriter$'`.
  Expected RED: behavioral failure (`rejectionCalls` 0). Maps to
  `internal/missions/application/review_contract.go` and test doubles.
- [x] **T-2 — Application RED: raising a new dispute uses a creation write.**
  Outcome: `tests/unit/missions/application/dispute_test.go` fails because the
  handler never calls `SaveNewDispute(contract, disputeID)`. Command:
  `go test -count=1 ./tests/unit/missions/application -run '^TestRaiseDispute_UsesFocusedCreationWriter$'`.
  Expected RED: behavioral failure (`createCalls` 0). Maps to
  `internal/missions/application/dispute.go` and test doubles.
- [x] **T-3 — Domain RED: duplicate dispute identity is rejected.**
  Outcome: `tests/unit/missions/domain/contract_dispute_test.go` fails because
  raising the same objective/player key twice currently overwrites the first
  dispute. Cover duplicate-open and duplicate-resolved cases. Command:
  `go test -count=1 ./tests/unit/missions/domain -run '^TestRaiseDispute_Duplicate'` .
  Expected RED: behavioral failure (second raise succeeds/resolution erased).
  Maps to `internal/missions/domain/dispute.go` and `errors.go`.
- [x] **T-4 — Domain/Application GREEN/BLUE and layer gates.**
  Implement only the mapped duplicate-dispute invariant and focused port
  routing. Update hand-written doubles. Composition may temporarily fail on the
  missing infrastructure methods until Wave 3, as in prior changes. Commands:
  focused tests plus `go test -count=1 ./tests/unit/missions/domain` and
  `go test -count=1 ./tests/unit/missions/application`.

## Wave 2 — Boundary RED

- [x] **T-5 — Infrastructure RED: stale verdicts conflict in both directions.**
  New tests in `tests/integration/infrastructure/dynamodb/contract_verdict_race_test.go`:
  commit approval then attempt stale rejection; commit rejection then attempt
  stale approval. Assert coherent state and ledger. Command:
  `go test -count=1 ./tests/integration/infrastructure/dynamodb -run '^TestContractStore_(RejectionCannotOverwriteCommittedApproval|ApprovalCannotOverwriteCommittedRejection)$'`.
  Expected RED: behavioral failure and/or compile failure on missing
  `SaveRejected`. Maps to `contract_store_review.go`, new rejection adapter,
  and transaction error mapping.
- [x] **T-6 — Infrastructure RED: submit releases active slots only.**
  New test in `contract_store_submit_test.go`: seeded active slot is removed
  when `Save` persists `PENDING_VALIDATION`; the same-definition reservation
  remains. Command:
  `go test -count=1 ./tests/integration/infrastructure/dynamodb -run '^TestContractStore_SubmitReleasesActiveSlotsAndKeepsDefinitionReservation$'`.
  Expected RED: active slot remains occupied. Maps to `contract_store.go`.
- [x] **T-7 — Infrastructure RED: review queue follows pagination.**
  New test in `contract_store_list_pagination_test.go`: large closed contract
  rows fill the first DynamoDB page before a lexicographically later pending
  row; `ListPendingReview` still returns it. Command:
  `go test -count=1 ./tests/integration/infrastructure/dynamodb -run '^TestContractStore_ListPendingReviewReadsAllPages$'`.
  Expected RED: pending contract omitted. Maps to `contract_store_list.go`.
- [x] **T-8 — Infrastructure RED: stale dispute create cannot erase resolution.**
  New test in `contract_disputes_test.go` or focused new file: create and
  resolve, then use a pre-resolution snapshot to raise/create the same dispute;
  assert `ErrDisputeAlreadyExists`, stored state `RESOLVED`, and `ResolvedBy`.
  Command:
  `go test -count=1 ./tests/integration/infrastructure/dynamodb -run '^TestContractStore_StaleDisputeCreateCannotOverwriteResolution$'`.
  Expected RED: compile failure on `SaveNewDispute` before the adapter exists;
  after domain-only implementation it must fail behaviorally by overwriting.
  Maps to the new dispute-write adapter.
- [x] **T-9 — Public-boundary RED: duplicate dispute returns 422.**
  Extend `tests/integration/http/contract_disputes_test.go`: through the real
  HTTP handler/application boundary, duplicate creation for an already resolved
  dispute returns `422 DISPUTE_ALREADY_EXISTS` and does not overwrite the
  stored aggregate. Command:
  `go test -count=1 ./tests/integration/http -run '^TestDisputeEndpoint_ReraiseResolvedDisputeRejected$'`.
  Expected RED: currently `201` and overwrite. Maps to HTTP error mapping and
  application/domain behavior.
- [x] **T-10 — Scoped Gate 3-BOUNDARY.** Review T-5..T-9 RED evidence before
  outer production edits.

## Wave 3 — Infrastructure/Interface/Composition GREEN

- [x] **T-11 — Persistence GREEN: verdict state fences.**
  Implement approval pending fence and `SaveRejected` adapter; wire composition.
  Run T-5 plus neighboring review-store integration tests.
- [x] **T-12 — Persistence GREEN: submit active-slot release.**
  Implement the `PENDING_VALIDATION` release transaction. Run T-6 plus
  neighboring acceptance/departure tests proving reservations survive.
- [x] **T-13 — Persistence GREEN: paginated contract listing.**
  Implement complete query pagination. Run T-7 plus list/review-queue tests.
- [x] **T-14 — Persistence/HTTP GREEN: atomic dispute uniqueness.**
  Implement the guard transaction, append-only dispute creation, focused conditional resolution, and public error mapping; wire composition.
  Run T-8/T-9 plus existing dispute tests.
- [x] **T-15 — Composition and critical public journey verification.**
  Run real composition/local-service checks for submit/review/dispute behavior;
  record critical-E2E evidence in `verification.md`.

## Wave 4 — BLUE And Risk Gates

- [x] **T-16 — BLUE/cleanup.** Enforce file-size inventory, gofmt/vet,
  architecture, compact helpers, and no implementation-mirroring tests while
  green.
- [x] **T-17 — Risk gates.** Documentation gate, coverage, mutation, security,
  critical E2E, full validator, independent security review, independent PR
  review. Record exact commands/results in `verification.md` and
  `security-review.md`.
- [x] **T-17A — Project coverage gate restoration.** The initial 85.24%
  project measurement did not satisfy the documented 90% L3 gate. Re-activate
  the existing integration-tagged behavior suite in the validator and CI,
  repair the preview fixtures so they are self-contained and idempotent, and
  enforce a block-wise project coverage measurement of at least 90%. Evidence:
  `evidence/coverage-90/`.
- [x] **T-18 — Final review, consolidation, archive, PR update.** Final human
  approval received; canonical spec merged, `specs/index.md` updated, change
  archived, and delivery committed on the PR #14 branch.
## Post-archive CI correction (2026-12-05)

- [x] **T-19 — Correct the coverage toolchain and close the true project gap.**
  CI run `47534962890` exposed that the earlier 90.14%/90.30% measurements were
  inflated by Go 1.27.0 coverage defect golang/go#80974. The user approved the
  correction scope: focused public-boundary tests plus a patched toolchain pin.
  `tools/test-workflow-contract.sh` RED: missing `go 1.27.4`; GREEN after the
  `go.mod` pin. Dispute listing/error mapping and approval/lifecycle error
  mapping tests were added without production service changes. Corrected
  pre-remediation measurement: 89.10% (4072/4570); focused probe after the
  tests: 90.13% estimate (4119/4570, +47 covered statements). Final full
  validator: PASS, project coverage 90.11% (4118/4570), race and tagged
  integration suites green. Evidence: `evidence/ci-coverage-remediation/`.
