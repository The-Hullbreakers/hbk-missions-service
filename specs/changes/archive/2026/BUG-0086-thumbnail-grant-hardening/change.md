---
change_id: BUG-0086
change_title: Harden evidence thumbnail grants against review findings
status: archived
validation_status: passed
final_human_approval: approved
verified_at: 2026-12-07
source_revision: cad8e7f (feature head incl. BUG-0086 hardening)
risk: L2
context_scope: none
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/BUG-0086-thumbnail-grant-hardening/
archive_path: specs/changes/archive/2026/BUG-0086-thumbnail-grant-hardening/
base_commit: 1dda7f6 (feature/CHG-0085-evidence-thumbnail-grants)
feature_branch: feature/CHG-0085-evidence-thumbnail-grants
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_FIX_BUG_WORKFLOW
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-GO_REST_API_WORKFLOW
execution_mode: sequential
max_parallel_agents: 1
created: 2026-12-07
updated: 2026-12-07
---

# BUG-0086 — Harden evidence thumbnail grants against review findings

## Defect and approval

Post-merge-candidate security review of CHG-0085 (PR #20) reported five
findings against the thumbnail grant flow. All are production defects in
`hbk-missions-service`; one requires a companion client change in
`hbk-web-app` (CHG-220 branch) so the signed conditional header is sent.

Approved by user in main Devin session 2026-12-07 ("fix all findings",
plan approval covering both repositories).

## Findings and classification

All classified as production defects at L2 — they touch the authorization
and storage-trust boundary but not the canonical contract shape:

1. **Write-once not enforced by S3** — `PresignUpload` grants already
   issued for a `.thumb` key still allowed writes after the first
   thumbnail was stored; the application `Exists` check only gates grant
   issuance. Fixed by signing `If-None-Match: *` on thumbnail grants
   (`PresignUploadOnce`); S3 rejects a second PUT with `412`.
2. **`.thumb` key accepted as `media_uri`** — `HandleWithVariant`
   evaluated retraction/existence on the derived key, letting a reviewer
   read a thumbnail whose parent was retracted. Fixed by rejecting
   `IsThumbnail()` references after the member manifest gate.
3. **First thumbnail upload failed on AWS** — `HeadObject` on a missing
   key returns `403`, not `404`, without `s3:ListBucket`; the Lambda role
   lacked it, so `Exists` surfaced a storage error and first uploads (and
   missing-thumbnail reads) failed. Fixed by granting `s3:ListBucket` on
   the evidence bucket only.
4. **Parent metadata error failed the thumbnail grant** — `Stat` errors
   discarded an already-authorized, signed URL. `media_kind` is optional
   per contract; fixed by omitting it whenever `Stat` fails or reports no
   stored parent.
5. **Explicit `variant: ""`/`null` read original media** — JSON decoding
   into a string could not distinguish absent from explicit empty/null.
   Fixed at the HTTP boundary with `json.RawMessage`: only an absent
   field defaults; explicit null/empty/non-string resolve `400`.

## Scope

In scope: `internal/missions/application` (read/thumbnail handlers, ports),
`internal/missions/infrastructure/s3` (presign adapter),
`internal/missions/interface/http` (media-url variant decoding),
`template.yaml` (Lambda S3 policy), `docs/` contract notes, unit and
integration tests. Companion: `hbk-web-app` thumbnail PUT sends
`If-None-Match: *` and maps `412` to `EVIDENCE_MEDIA_INVALID`.

Out of scope: original (non-thumbnail) upload grants — keys are
server-generated and unique; contract, manifest, or removal semantics;
any API shape change.

## Risks and rollback

- LocalStack 3.0.2 does not enforce S3 conditional writes or signed-header
  presence, so store-level `412` rejection is verified by signature
  coverage (`X-Amz-SignedHeaders` contains `if-none-match`) plus AWS
  documented semantics; first-upload `404` behavior requires the new IAM
  grant and can only be fully verified on AWS.
- Rollback: revert this change's commits; the presigned-URL contract is
  backward compatible for readers (variant strictness only rejects
  previously-accepted malformed input).
