---
change_id: BUG-0079
change_title: Route evidence media grants through a configurable public endpoint
status: active
validation_status: pending
final_human_approval: pending
risk: L2
context_scope: none
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/active/BUG-0079-evidence-presign-public-endpoint/
archive_path: specs/changes/archive/2026/BUG-0079-evidence-presign-public-endpoint/
base_commit: 133e672 (feature/CHG-0078-member-evidence-readback)
feature_branch: feature/CHG-0078-member-evidence-readback
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_FIX_BUG_WORKFLOW
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-GO_REST_API_WORKFLOW
execution_mode: sequential
max_parallel_agents: 1
created: 2026-12-05
updated: 2026-12-05
---

# BUG-0079 — Route evidence media grants through a configurable public endpoint

## Defect and approval

During the authenticated member evidence read-back verification on the local
shared stack (`https://localhost:5174` → `https://localhost:8443` gateway →
missions service), the browser blocked the presigned evidence `PUT` as mixed
content: the grant URL is signed against
`S3_ENDPOINT_URL=http://localhost.localstack.cloud:4566`, a plain-HTTP
endpoint. The blocked upload meant no evidence was staged, so the follow-up
`POST .../submit` correctly returned `422 EVIDENCE_REQUIRED`. The defect is
not the submit guard; it is that presigned media grants are always signed
against the same endpoint the service uses for server-side S3 calls, leaving
no way to hand browsers an HTTPS-reachable URL when the S3 endpoint itself is
plain HTTP (local LocalStack, or any deployment fronting S3 with a proxy).

Approved by user in main Devin session 2026-12-05 as part of the portfolio
plan covering `hbk-missions-service` and `hbk-shared-infrastructure`; the
missions wave is committed on `feature/CHG-0078-member-evidence-readback` per
user direction so the running local verification build carries the fix.

## Classification

- Type: defect / configuration gap in the evidence media adapter boundary.
- Risk: L2 — adapter/configuration change; no contract shape, authorization,
  or domain-rule change. The public API response fields are unchanged.
- Canonical capability: `mission-contract-fulfillment` (`REQ-MCF-014`,
  `REQ-MCF-016`, `REQ-MCF-017`).

## Scope

In scope:

- Optional `S3_PRESIGN_ENDPOINT_URL` deployment setting. When set, the
  evidence store's presign client signs `upload_url` and `download_url`
  grants against that endpoint while server-side S3 operations
  (`Exists`/`HeadObject`) keep using `S3_ENDPOINT_URL`. When unset, behavior
  is identical to today.
- Focused unit coverage proving grant URLs honor the override and that the
  default path is unchanged.

Out of scope:

- Any change to grant semantics, key layout, expiry, authorization, or the
  HTTP contract.
- Shared-infrastructure gateway/env changes (separate approved track).
- Web app changes (none required).

## Acceptance

- With `S3_PRESIGN_ENDPOINT_URL=https://localhost:8443`, both
  `upload_url` and `download_url` grants are presigned against that HTTPS
  origin (path-style bucket key preserved).
- With the variable unset, grants are identical to current behavior.
- Server-side `Exists` checks continue to use `S3_ENDPOINT_URL`.
