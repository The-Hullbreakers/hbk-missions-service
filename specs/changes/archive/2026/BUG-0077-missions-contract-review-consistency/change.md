---
change_id: BUG-0077
title: Restore mission contract review consistency
status: archived
validation_status: passed
final_human_approval: approved
risk: L3
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/BUG-0077-missions-contract-review-consistency/
archive_path: specs/changes/archive/2026/BUG-0077-missions-contract-review-consistency/
verified_at: 2026-12-05
source_revision: e1257e5fc3c8c97c61dd0ea10ea9ce07f63e4627 + reviewed working-tree diff
reviewer: user
residual_risk: intra-stage aggregate writes retain the previously documented versioning limits; some rare conditional write conflicts still surface as wrapped infrastructure errors rather than dedicated public codes; dispute lifecycle preconditions and reason-length bounds remain hardening candidates
base_commit: e51a6d784f6e4e1784c8103bff989d4cae55147e (origin/staging)
feature_branch: feature/BUG-0076-missions-gateway-route-reconciliation
context_scope: none
context_scope_reason: repository holds no specs/context snapshot store
execution_mode: sequential
depends_on: []
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
  - WORKFLOW-COMMON_SDD_CRITICAL_E2E_WORKFLOW
  - WORKFLOW-COMMON_SDD_MUTATION_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_COVERAGE_GATE_WORKFLOW
created: 2026-12-04
updated: 2026-12-05
---

# Change — Restore Mission Contract Review Consistency

## Intent

Close the contract-consistency defects exposed when BUG-0076 routed the
already-implemented review, submit, and dispute operations through the shared
Gateway. The canonical contract-fulfillment behavior is explicit: submission
frees active-contract slots, adjudication is atomic, reviewers see every
pending contract, and dispute resolution is immutable. Production currently
violates those guarantees in four narrow persistence/domain paths.

## Approval

The complete L3 plan, regression tests, production scope, and verification
sequence were approved by the user on 2026-12-04. The user explicitly approved
delivery on the existing PR #14 branch rather than a separate follow-up PR, so
the isolated-branch default is intentionally superseded for this change.

## Defects

### BUG-0077-01 — Competing verdicts can corrupt adjudication

- Classification: production defect (concurrency, write integrity).
- Expected: only one verdict can commit for a `PENDING_VALIDATION` contract.
  A stale approve/reject verdict conflicts atomically and leaves contract and
  ledger coherent.
- Actual: approval and rejection read a pending snapshot, but their writes do
  not require the stored contract to still be pending. Rejection can overwrite
  a committed approval, leaving the contract `DISQUALIFIED` while approved
  credits remain in the ledger; the inverse race can resurrect credits after a
  rejection.
- Regression anchor: `REG-0077-01`.

### BUG-0077-02 — Submission keeps active slots occupied

- Classification: production defect. CHG-0053 recorded this exact defect as
  out-of-scope follow-up work; this change owns it.
- Expected (`REQ-MCF-019` / `REQ-MB-003`): submitting a contract frees every
  roster member's active-contract slot while the per-definition reservation
  continues to block retaking the same mission definition.
- Actual: `ContractStore.Save` releases active slots only on terminal writes.
  A player at the limit cannot accept a different definition while the
  submitted contract awaits review.
- Regression anchor: `REG-0077-02`.

### BUG-0077-03 — Review queue silently stops at the first DynamoDB page

- Classification: production defect.
- Expected (`REQ-MCF-021`): the review queue returns every contract in
  `PENDING_VALIDATION`.
- Actual: `listAll` executes one unfiltered Query and ignores
  `LastEvaluatedKey`; pending contracts after the first page never become
  visible.
- Regression anchor: `REG-0077-03`.

### BUG-0077-04 — Re-raising a dispute can erase moderator resolution

- Classification: production defect and broken access control (CWE-863).
- Expected (`REQ-MCF-024`): one dispute exists per contract/objective/member;
  resolution is immutable and cannot be reopened by the dispute author.
- Actual: `RaiseDispute` blindly assigns the deterministic dispute key,
  replacing an existing open or resolved dispute with a fresh `OPEN` record.
  A stale concurrent create can overwrite a committed resolution because no
  persistence-time uniqueness guard exists.
- Regression anchor: `REG-0077-04`.

## User Stories

- **US-0077-01 — Reviewer decisions stay coherent:** As a moderator, when two
  verdicts race, exactly one decision commits and the contract and ledger never
  disagree.
- **US-0077-02 — Submitted work no longer consumes capacity:** As a player,
  once I submit a mission for review, I can use my active-mission capacity for
  different work while still being unable to retake the submitted definition.
- **US-0077-03 — Reviewers see all submitted work:** As a moderator, I can
  discover every pending contract even when contract history exceeds one
  storage page.
- **US-0077-04 — Dispute resolutions are trustworthy:** As a moderator, my
  resolution cannot be erased or reopened by the member who raised the dispute.

## Regression Requirements

- **REG-0077-01 — Verdict commit requires pending state:** approval and
  rejection writes commit only while the stored contract remains
  `PENDING_VALIDATION`; otherwise they conflict atomically.
- **REG-0077-02 — Submit releases active slots atomically:** the same write
  that persists `PENDING_VALIDATION` removes the contract from roster active
  sets while preserving definition reservations.
- **REG-0077-03 — Review queue reads every page:** contract listing follows
  DynamoDB pagination until no `LastEvaluatedKey` remains.
- **REG-0077-04 — Dispute creation is unique and immutable:** duplicate
  creation is rejected in domain/application behavior and enforced atomically
  at persistence time, including against stale snapshots.

## Risk Classification

**L3** — concurrency/idempotency, public API behavior, and authorization/write
integrity. Requires BDD examples, per-layer RED/GREEN/BLUE, security review,
coverage, mutation, critical E2E, rollout/rollback, and independent review.

## Non-Goals

- No general optimistic versioning for unrelated contract mutations.
- No redesign of dispute storage beyond the minimum uniqueness guard needed to
  close this defect.
- No Gateway/template changes; BUG-0076 already owns route exposure.
- No deployment, merge, or production data reconciliation.

## Rollback

Rollback is code-only. The dispute-guard items are write-only tombstones and
inert to readers; they may remain harmlessly until an explicit data-cleanup
decision. See `rollout.md`.
