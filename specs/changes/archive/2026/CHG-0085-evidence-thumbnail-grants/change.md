---
change_id: CHG-0085
change_title: Issue evidence thumbnail upload and read grants
title: Issue evidence thumbnail upload and read grants
status: archived
validation_status: passed
final_human_approval: approved
verified_at: 2026-12-07
source_revision: e06acac0 (feature head incl. docs commit)
risk: L2
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/CHG-0085-evidence-thumbnail-grants/
archive_path: specs/changes/archive/2026/CHG-0085-evidence-thumbnail-grants/
base_commit: 32e7477 (staging)
feature_branch: feature/CHG-0085-evidence-thumbnail-grants
context_scope: none
execution_mode: sequential
max_parallel_agents: 1
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
  - WORKFLOW-COMMON_SDD_REVIEW_TEST_EVIDENCE_WORKFLOW
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-COMMON_SDD_COVERAGE_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_MUTATION_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_UPDATE_DOCUMENTATION_WORKFLOW
  - WORKFLOW-COMMON_SDD_CLEAN_UP_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_VERIFY_SPEC_WORKFLOW
created: 2026-12-07
updated: 2026-12-07
---

# CHG-0085 — Issue evidence thumbnail upload and read grants

Gate 1 — complete plan, spec delta, tests, mapped production scope and
verification approved by the user in the main Devin session on 2026-12-07
through the portfolio change plan ("portfolio plan approved 2026-12-07";
this repository is wave 2 — producer — for the hbk-web-app CHG-220
thumbnail-preview consumer in wave 3). That single approval is reused
here; no further plan or RED approval is requested. Worktree
`hbk-missions-service-chg-0085` on branch
`feature/CHG-0085-evidence-thumbnail-grants` (base `staging` @ 32e7477).
Session `devin-chg-0085-thumbnails` in the shared agent-coordination
registry. The final human review was approved on 2026-12-07; delivery
(consolidation, archive, push, PR) was executed under that approval —
the PR is left open and unmerged for reviewer merge.

Unrelated active change `CHG-0043-racing-catalog-deployment` (deployment
catalog scope) is disjoint and untouched.

## Intent

The web app renders evidence galleries faster when the service can hand
clients a bounded-size image thumbnail alongside the original media. The
producer side adds an additive contract: a dedicated upload grant for a
derived thumbnail key, a `variant` selector on the existing read-grant
endpoint, and removal that cleans up both objects.

## Business outcome

- `POST /api/v1/missions/contracts/{contract_id}/evidence/thumbnail-url`
  accepts `{"media_uri", "content_type", "content_length"}` and returns
  `201` with `{"upload_url", "thumbnail_uri"}` — a presigned PUT bound to
  the derived key `evidence/{contract_id}/{object_id}.thumb`, image
  content types only, declared size bounded by 512 KiB
  (`EVIDENCE_THUMBNAIL_MAX_BYTES`). Authority and lifecycle guards are
  identical to `upload-url` (roster member or `admin`/`moderator`,
  `IN_PROGRESS` only).
- `POST /api/v1/missions/contracts/{contract_id}/evidence/media-url`
  accepts an optional `variant`: `"original"` (default when absent) or
  `"thumbnail"`; any other value resolves `400` `BAD_REQUEST`. For
  `"thumbnail"`, authorization and the retraction check are evaluated on
  the parent `media_uri` with identical semantics to today; the grant is
  issued for the derived thumbnail key, a missing thumbnail resolves
  `422` `EVIDENCE_MEDIA_INVALID`, and the response carries optional
  `media_kind` — the parent object's `Content-Type` — so clients can pick
  a renderer.
- Evidence removal deletes both the media object and its derived
  thumbnail key; S3 deletes are idempotent.

## Acceptance scenarios

- A roster member of an `IN_PROGRESS` contract requests a thumbnail grant
  for a contract-owned `media_uri` with `content_type: image/webp` —
  `201` with `upload_url` bound to `evidence/{cid}/{oid}.thumb` and
  `thumbnail_uri` echoing it.
- A member requests a thumbnail grant with a foreign-contract `media_uri`
  — `422` `EVIDENCE_MEDIA_INVALID`; with `content_type: video/mp4` —
  `400` `INVALID_REQUEST`; with a `content_length` above 512 KiB —
  `422` `INVALID_REQUEST` (the same mapping `upload-url` applies); on an
  `ACCEPTED`/terminal contract — `422` `CONTRACT_NOT_IN_PROGRESS`; an
  outsider — `403`.
- A member requests `media-url` with `variant: "thumbnail"` for attached
  media whose thumbnail exists — `200` with `download_url` for the
  `.thumb` key and `media_kind` equal to the parent's content type.
- A member requests `variant: "thumbnail"` for an unattached or retracted
  parent — `403 FORBIDDEN`, indistinguishable from the original denial;
  a reviewer requesting a retracted parent keeps `422`
  `EVIDENCE_MEDIA_INVALID`. A missing thumbnail object resolves `422`
  `EVIDENCE_MEDIA_INVALID` so clients can fall back to the original.
- A member requests `media-url` with `variant: "huge"` — `400`
  `BAD_REQUEST`; omitted `variant` keeps today's behavior byte-for-byte.
- Removing staged or unstaged evidence deletes both the media object and
  its `.thumb` key; a second removal still resolves cleanly.
