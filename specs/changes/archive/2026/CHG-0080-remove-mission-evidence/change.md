---
change_id: CHG-0080
title: Remove staged mission evidence media
status: archived
validation_status: passed
final_human_approval: approved
risk: L2
canonical_action: modify
change_action: create_delta
canonical_path: specs/capabilities/mission-contract-fulfillment/spec.md
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/CHG-0080-remove-mission-evidence/
archive_path: specs/changes/archive/2026/CHG-0080-remove-mission-evidence/
verified_at: 2026-12-05
source_revision: 305e178 + reviewed working-tree diff
reviewer: user
residual_risk: pending-credits list is not fenced on the generic Save (lost
  update between concurrent evidence/remove writes — pre-existing, unchanged);
  blob delete is best-effort leaving possible orphan objects (removed flag
  still blocks reads); coverage margin 90.06% vs 90% floor; teammate removal
  via roster scope (canAdjudicate) is spec-sanctioned; evidence-confirm path
  still surfaces the generic error on a raced fenced save
base_commit: 305e178 (origin/staging)
feature_branch: feature/CHG-0080-remove-mission-evidence
context_scope: none
context_scope_reason: single bounded backend change; canonical spec plus this
  archive are the record
execution_mode: sequential
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
  - WORKFLOW-COMMON_SDD_REVIEW_TEST_EVIDENCE_WORKFLOW
  - WORKFLOW-COMMON_SDD_COVERAGE_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_MUTATION_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_UPDATE_DOCUMENTATION_WORKFLOW
  - WORKFLOW-COMMON_SDD_CLEAN_UP_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_VERIFY_SPEC_WORKFLOW
---

# Remove staged mission evidence media

Gate 1 — complete plan, spec delta, tests, mapped production scope and
verification approved by the user in the main Devin session on 2026-12-05
through `WORKFLOW-COMMON_SDD_PORTFOLIO_CHANGE_WORKFLOW` (portfolio plan
pairing this producer change with consumer hbk-web-app CHG-211). That
single approval is reused here; no further plan or RED approval is
requested. Worktree `hbk-missions-service-chg-0080` on branch
`feature/CHG-0080-remove-mission-evidence` (base origin/staging @
305e178846fe8fae0425d845e733bd49b5f1d47e). No commits, pushes, merges,
deploys, or PRs — the main session owns delivery.

An authorized caller (roster member or admin/moderator) may retract an
uploaded evidence object while the contract is still `IN_PROGRESS`.
`DELETE /api/v1/missions/contracts/{contract_id}/evidence/{object_id}`
flags the media reference on the staged pending credit as `removed`,
persists that flag, and then deletes the stored blob. The flag — not the
blob — is the read barrier: removed media can no longer satisfy the
review-evidence bar nor receive a read grant, and the credit itself stays
staged for adjudication with `removed: true` visible in contract detail.

## Acceptance scenarios

- `DELETE .../evidence/{object_id}` on an `IN_PROGRESS` contract whose
  pending credit carries that media reference answers `204 No Content`;
  the staged credit keeps `media_uri` with `removed: true`.
- An outsider without a privileged role receives `403 FORBIDDEN`.
- A non-`IN_PROGRESS` contract resolves `422 CONTRACT_NOT_IN_PROGRESS`.
- An unknown, foreign, traversal-shaped, empty, or already-removed object
  reference resolves `422 EVIDENCE_MEDIA_INVALID`; a second DELETE of the
  same object is therefore `422`.
- After removal, `POST .../evidence/media-url` for the removed reference
  resolves `422 EVIDENCE_MEDIA_INVALID` for every caller class, before
  any object-existence check.
- A contract whose only media-backed credit is removed fails `submit`
  with `422 EVIDENCE_REQUIRED`.
- The `removed` flag survives the DynamoDB round-trip and approval into
  the merit-ledger item, and appears as `removed: true` in the
  `pending_credits` entry of both member and reviewer contract detail.
- A storage-delete failure after the flag is persisted is logged and
  still resolves `204` — the leftover blob is storage hygiene, not
  authorization.

## Layer gates / verification

- TEST-0080-APP-* — application RED first (`RemoveEvidenceHandler` and
  the `RequestEvidenceReadHandler` removed-media rejection) with
  hand-written port doubles.
- TEST-0080-DOM-* — domain RED/GREEN for `MeritCredit.Removed`,
  `RemoveEvidence`, `EvidenceRemoved`, `hasStagedEvidence` and
  `CanReadOwnEvidence` semantics.
- TEST-0080-HTTP-* — boundary RED/GREEN for the new route, error mapping
  and detail projection.
- TEST-0080-E2E-001 — composition journey: upload grant → confirm →
  DELETE → media-url denied → member detail shows `removed: true` →
  second DELETE `422`.
- TEST-0080-INF-001 — S3 adapter delete round-trip against LocalStack.
- Coverage ≥90% affected scope, mutation probes on the new domain/use-case
  logic, `tools/validate-sdd-change.sh` green.
