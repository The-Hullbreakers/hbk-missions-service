---
change_id: BUG-0082
change_title: Close evidence-retraction integrity gaps in verdicts, approval scale, and marker checks
status: archived
validation_status: passed
final_human_approval: approved
risk: L2
context_scope: none
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/BUG-0082-evidence-verdict-marker-integrity/
archive_path: specs/changes/archive/2026/BUG-0082-evidence-verdict-marker-integrity/
verified_at: 2026-12-06
reviewer: user
base_commit: d425916 (feature/CHG-0080-remove-mission-evidence)
feature_branch: feature/CHG-0080-remove-mission-evidence
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_FIX_BUG_WORKFLOW
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
execution_mode: sequential
max_parallel_agents: 1
depends_on:
  - BUG-0081-evidence-retraction-integrity
created: 2026-12-06
updated: 2026-12-06
---

# BUG-0082 — Close evidence-retraction integrity gaps in verdicts, approval scale, and marker checks

## Defect and approval

Devin Review of PR #17 (`feature/CHG-0080-remove-mission-evidence`, post
BUG-0081) reported four defects against the evidence-retraction delivery:

1. **SEC — Verdicts reopen retracted evidence access**
   (`request_evidence_read.go:51`, CWE-863): `Reject()` and per-unit verdicts
   drop pending credits, and `ReplaceEvidence` swaps a removed credit's
   `media_uri`. For rows whose only retraction record is the `removed` flag
   (credits flagged before the durable retraction set existed), dropping or
   swapping the credit erases the last record — `EvidenceRemoved` then
   returns false and a reviewer can presign a read grant for the retracted
   object when its best-effort blob delete failed.
2. **Approval blocked by 49 distinct uploads**
   (`contract_store_adjudication_fence.go:20`): `saveCreditBearing` appends
   one marker `ConditionCheck` per distinct pending-credit media URI. A
   solo approval of 49 credits with distinct uploads needs 53 write actions
   plus the season fence and 49 marker checks = 102, over DynamoDB's
   100-action transaction limit; the whole approval fails and no credits
   materialize.
3. **Stranded marker blocks mission submission**
   (`contract_store_evidence_removal.go:104`): when `deleteUnstaged` leaves
   a tombstone it could not withdraw and a later staged removal flags the
   credits, `retractionMarkerChecks` still checks the *removed* credits'
   URIs. Submit and per-unit replacement then fail with
   `EVIDENCE_MEDIA_INVALID` even though independent live evidence exists,
   and no DELETE can repair it once the blob is gone.
4. **Separate errors for transaction checks**
   (`contract_store_adjudication_fence.go:20`): marker-check failures are
   classified before write-range conditional failures, so a transaction
   cancelled on both a contract-put/credit condition and a marker reports
   `EVIDENCE_MEDIA_INVALID` and masks the write-conflict/duplicate signal
   callers map from the original item positions.

Approved by user in main Devin session 2026-12-06: fix all four findings on
`feature/CHG-0080-remove-mission-evidence` and push to the same branch
(PR #17).

## Classification

- Type: production defects (one security, three correctness/availability).
- Risk: L2 — bounded fixes inside the owning capability; no API contract,
  authorization model, or new boundary changes. Security gate selected
  because finding 1 touches an authorization-relevant read path.
- Canonical capability: `mission-contract-fulfillment` (`REQ-MCF-010`,
  `REQ-MCF-016`, `REQ-MCF-019`, `REQ-MCF-020`, `REQ-MCF-028`).

## Scope

In scope:

- Domain: adjudication (`applyVerdict`, `Reject`) and `ReplaceEvidence`
  preserve every dropped/swapped removed media reference in the durable
  retraction set.
- Infrastructure: approval writes (`SaveApproved`) keep the season and
  revision fences but omit per-object marker checks — approval attaches no
  new evidence.
- Infrastructure: marker checks cover only live (non-removed) pending-credit
  media; removed credits never block staging writes.
- Infrastructure: transaction-cancellation classification evaluates
  write-range conditional failures before marker-check failures so each
  region reports its own error.
- Regression tests at domain and DynamoDB-integration level per finding.

Out of scope:

- Any API shape, authorization rule, or evidence lifecycle change beyond
  the four findings.
- Marker tombstone TTL/cleanup (accepted residual from BUG-0081).
- `hbk-web-app` (no consumer change required).

## Residual risk

- Contracts adjudicated by a pre-fix verdict that dropped a flag-only
  removed credit may already have lost the retraction record; a one-time
  audit of live `evidence/*` objects vs `RetractedEvidence`/ledger `Removed`
  flags is recommended if production data predates BUG-0081.
- Approval (and the staging path) still commits in a single DynamoDB
  transaction: ~96 staged credits is the hard ceiling; beyond that needs a
  batching redesign. Pre-existing, recorded in the canonical spec.
- `saveAdjudicated` relies on the unstaged-deletion protocol's consistent
  re-read invariant; a composition-time assertion of the consistent reader
  is a possible hardening follow-up.

## Acceptance

- A removed credit whose URI exists only as a `removed` flag still resolves
  `EvidenceRemoved` after reject, per-unit verdict, or replacement —
  reviewers keep receiving `EVIDENCE_MEDIA_INVALID` for the retracted
  object.
- Approving a pending contract with >= 49 distinct solo evidence uploads
  commits contract, ledger credits, and slot/reservation releases inside
  the DynamoDB transaction limit.
- A stranded retraction marker on a removed credit's URI does not block
  submit or replacement of independent live evidence.
- A transaction cancelled on both a write condition and a marker check
  surfaces the write-range error (conflict/duplicate), not the evidence
  error.
