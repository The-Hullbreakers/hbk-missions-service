---
change_id: BUG-0081
title: Restore evidence retraction integrity across reads, writes, and storage
status: archived
validation_status: passed
final_human_approval: approved
risk: L3
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/BUG-0081-evidence-retraction-integrity/
archive_path: specs/changes/archive/2026/BUG-0081-evidence-retraction-integrity/
verified_at: 2026-12-06
source_revision: b4318db + reviewed working-tree diff
reviewer: user
residual_risk: unstaged-deletion tombstones are permanent with no TTL
  (accepted follow-up); reviewer read path consults the retraction set and
  credit flags but not the object tombstone (narrow window — failed deletes
  propagate for retry); ErrContractWriteConflict surfaces as 422
  CONTRACT_STATE_INVALID consistent with existing mapping; legacy rows
  without a Revision attribute are tolerated by the fence until first
  post-upgrade write; single conflict reload bound; DynamoDB-local models
  transact cancellation faithfully but AWS semantics are emulator-verified
  per repo convention; S3 noncurrent expiry is lifecycle-bounded (30d),
  not immediate physical deletion
context_scope: none
context_scope_reason: single bounded backend change paired with the
  hbk-web-app consumer delta; canonical spec plus this archive are the
  record
base_commit: b4318db (feature/CHG-0080-remove-mission-evidence)
feature_branch: feature/CHG-0080-remove-mission-evidence
context_scope: none
context_scope_reason: repository holds no specs/context snapshot store
execution_mode: sequential
max_parallel_agents: 1
depends_on: []
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_FIX_BUG_WORKFLOW
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_MUTATION_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_COVERAGE_GATE_WORKFLOW
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-GO_REST_API_WORKFLOW
created: 2026-12-06
updated: 2026-12-06
---

# Change — Restore Evidence Retraction Integrity

## Intent

Close the six defects exposed by review of the CHG-0080 evidence-removal
delivery: retracted media can become readable again after adjudication,
retracted units can never receive replacement media, unfenced whole-contract
writes can resurrect retracted evidence or delete confirmed media, season
closure blocks legitimate retraction, and S3 versioning retains deleted
bytes. The canonical capability already owns evidence confirmation, read
grants, submission, review, and removal; this change restores and extends
that contract.

## Approval

The user approved the complete two-repository defect plan — scope (all six
findings), regression test plan, mapped fix scope, and verification — in the
main Devin session on 2026-12-06, including delivery on the existing
`feature/CHG-0080-remove-mission-evidence` branch (PR #17) and a sequential
`hbk-web-app` consumer change. This approval covers RED, technical Gate 3,
GREEN/BLUE, and the risk gates without further intermediate prompts.

## Defects

### BUG-0081-01 — Verdicts reopen retracted evidence access (CWE-863)

- Classification: production defect, broken access control.
- Expected (`REQ-MCF-016`, `REQ-MCF-028`): media retracted before or during
  review never again satisfies a read grant, including after the contract is
  adjudicated.
- Actual: `EvidenceRemoved` scans only `pendingCredits`; approve, reject,
  and per-unit verdicts drain or clear that set, so the removal record is
  lost and a reviewer can obtain a fresh presigned URL for the retracted
  object whenever the best-effort blob delete failed.
- Regression anchor: `REG-0081-01`.

### BUG-0081-02 — No replacement for retracted evidence

- Classification: production defect (missing contract behavior).
- Expected: a roster member or privileged caller can attach a fresh validated
  upload to a staged unit whose media was retracted, without creating a
  second credit or advancing progress; the old URI stays retracted forever.
- Actual: `confirm` counts the removed credit toward `confirmedUnits` and
  unit limits (`DUPLICATE_CONFIRMATION` / `OBJECTIVE_LIMIT_REACHED`), the
  API exposes no attach operation, and `submit` returns `EVIDENCE_REQUIRED`
  once every staged credit's media is removed — a one-unit contract can
  never enter review again.
- Regression anchor: `REG-0081-02`.

### BUG-0081-03 — Stale submission restores retracted evidence

- Classification: production defect (concurrency, write integrity).
- Expected (`REQ-MCF-019`, `REQ-MCF-028`): a whole-contract write computed on
  a pre-removal snapshot conflicts instead of erasing committed `removed`
  flags; a stale submit never re-evaluates the evidence bar on old state.
- Actual: `ContractStore.Save` fences only on departed/dispute sets and
  lifecycle state. A submit (or any whole-contract writer) that read before
  a committed removal writes back the full snapshot, resurrecting the live
  credit flags and erasing the removal record — the new conflict recheck
  never runs because the write succeeds.
- Regression anchor: `REG-0081-03`.

### BUG-0081-04 — Unstaged deletion breaks confirmed evidence

- Classification: production defect (concurrency, TOCTOU).
- Expected: an uploaded object is deleted outright only while no contract
  credit — committed or in-flight — references it; confirmation racing
  removal conflicts rather than staging deleted media.
- Actual: `deleteUnstaged` treats one eventually-consistent `Get` as proof
  no credit references the object, then deletes the blob. A confirmation
  committing between the read and the S3 delete leaves a live credit whose
  media no longer exists; the next submit can enter review on deleted
  evidence. No fence on ordinary saves catches this because the unstaged
  branch persists nothing.
- Regression anchor: `REG-0081-04`.

### BUG-0081-05 — Season closure blocks evidence retraction

- Classification: production defect.
- Expected (`REQ-MCF-028`): retraction stays available on in-progress
  contracts after season finalization because flipping attachment flags
  changes no merit, standing, or adjudication state.
- Actual: every credit-bearing contract write routes through the season
  adjudication fence (`seasonUnlockedCheck`); once the season finalizes,
  the flag-only removal write is rejected even though the season is closed
  to merit changes, not to evidence hygiene on work never submitted.
- Regression anchor: `REG-0081-05`.

### BUG-0081-06 — Deleted uploads remain in versioned storage

- Classification: production defect (operations, cost, data retention).
- Expected (`REQ-MCF-018`, `REQ-MCF-028`): a successful evidence delete
  bounds physical retention — the versioned bucket expires noncurrent
  versions instead of accumulating bytes forever behind delete markers.
- Actual: `EvidenceStore.Delete` only adds a delete marker; the bucket
  lifecycle expires current objects after 365 days but has no
  `NoncurrentVersionExpiration`, so every removed upload's bytes persist
  indefinitely. The existing test asserts only ordinary existence, which a
  delete marker already falsifies.
- Regression anchor: `REG-0081-06`.

## User Stories

- **US-0081-01 — Retracted media stays retracted:** As a reviewer, media a
  player retracted is never readable again, even after I approve, reject,
  or partially adjudicate the contract.
- **US-0081-02 — Players can replace retracted evidence:** As a roster
  member, when I retract a staged attachment I can upload a corrected one
  for the same unit and still submit the contract for review.
- **US-0081-03 — Concurrent writes cannot resurrect evidence:** As a
  player, a teammate's retraction is never silently undone by a racing
  submit or confirm, and my submit is re-evaluated against current state.
- **US-0081-04 — Deletion never orphans confirmed evidence:** As a player,
  removing an upload can never delete media that a committed or in-flight
  confirmation references.
- **US-0081-05 — Retraction survives season close:** As a player whose
  season finalized mid-contract, I can still retract staged media I never
  submitted for adjudication.
- **US-0081-06 — Deleted evidence actually leaves storage:** As an
  operator, removed uploads do not accumulate as unexpiring noncurrent
  S3 versions.

## Regression Requirements

- **REG-0081-01 — Durable retraction record:** a retracted media reference
  resolves `EVIDENCE_MEDIA_INVALID` for reviewers and `FORBIDDEN` for
  members at every lifecycle stage, including terminal contracts, because
  the retraction is persisted independently of pending credits.
- **REG-0081-02 — Replacement attach:** a new authenticated operation
  attaches validated media to an existing staged credit whose media was
  retracted; it creates no second credit, does not advance phases or
  consume unit limit, preserves the old URI's retraction, and the
  replacement satisfies the submit evidence bar.
- **REG-0081-03 — Revision-fenced writes:** every whole-contract write
  requires the stored contract revision to match the snapshot's; stale
  submit/removal/confirm writes conflict and are reloaded and re-evaluated
  once rather than overwriting committed evidence state.
- **REG-0081-04 — Tombstoned unstaged deletion:** unstaged deletion writes
  a durable per-object retraction marker before deleting the blob; credit
  staging writes carry a transactional check that no marker exists for any
  referenced media, so the two operations conflict atomically.
- **REG-0081-05 — Focused removal write:** flag-only evidence removal uses
  a conditional update of pending-credit attributes only — no season
  adjudication fence, no standings effect — still requiring
  `IN_PROGRESS` state, matching departed/dispute sets, and matching
  revision.
- **REG-0081-06 — Bounded noncurrent retention:** the evidence bucket
  lifecycle expires noncurrent versions within a bounded window, verified
  by a versioning-aware storage test.

## Risk Classification

**L3** — broken access control (CWE-863), concurrency/idempotency, public
API addition, persistence fencing, and infrastructure lifecycle. Requires
BDD examples, per-layer RED/GREEN/BLUE, security review, coverage, mutation,
critical E2E, rollout/rollback, and independent review.

## Non-Goals

- No frontend work in this repository; the `hbk-web-app` consumer change is
  a separate approved scope.
- No change to upload grants, presigning, CORS, or content validation.
- No migration of existing contract rows; legacy rows without `Revision`
  or `RetractedEvidence` attributes are tolerated by the fences.
- No replacement of live (non-retracted) media; the attach operation covers
  retracted staged credits only.
- No deployment, merge, or production data reconciliation.

## Rollback

Rollback is code-only. `RetractedEvidence` and `Revision` attributes are
inert to older readers; tombstone items are write-only markers never read
by rolled-back code. The lifecycle rule is additive. See `rollout.md`.
