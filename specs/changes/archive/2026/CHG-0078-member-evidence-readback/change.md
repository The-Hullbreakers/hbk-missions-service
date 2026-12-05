---
change_id: CHG-0078
title: Member evidence readback on own staged credits
status: archived
validation_status: passed
final_human_approval: approved
risk: L3
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/CHG-0078-member-evidence-readback/
archive_path: specs/changes/archive/2026/CHG-0078-member-evidence-readback/
verified_at: 2026-12-05
source_revision: 51bbd1c + reviewed working-tree diff
reviewer: user
residual_risk: members hold short-lived presigned GETs for their own staged
  evidence while a contract is IN_PROGRESS or PENDING_VALIDATION (intended);
  team-contract members may know a team media URI from the confirmation
  echo but the grant denies redemption, consistent with the projection
base_commit: 51bbd1c (origin/staging)
feature_branch: feature/CHG-0078-member-evidence-readback
context_scope: none
context_scope_reason: no durable cross-session context change; canonical spec
  plus this archive are the record
execution_mode: sequential
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
  - WORKFLOW-COMMON_SDD_CRITICAL_E2E_WORKFLOW
  - WORKFLOW-COMMON_SDD_MUTATION_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
  - WORKFLOW-COMMON_SDD_COVERAGE_GATE_WORKFLOW
created: 2026-12-05
updated: 2026-12-05
---

# Change — Member evidence readback on own staged credits

## Intent

When a member who picked up a mission (`IN_PROGRESS` contract) already
submitted evidence, reopening the contract detail must let them see and read
back their own evidence media. Today the member projection strips
`media_uri` from `pending_credits`, and media read grants are reviewer-only,
so a member can never reopen the evidence they uploaded.

## Approval

Approved by user in main Devin session 2026-12-05 (portfolio plan). This is
Wave 1 (producer) of an approved two-repository project plan; the backend
wave covers `hbk-missions-service` only. No commits, pushes, merges, deploys,
or PRs — the main session owns delivery.

Trust-boundary decision: **user approved solo-only readback in main Devin
session 2026-12-05 after security review** — member readback applies only to
credits staged under the caller's own player `recipient_id` (solo
contracts); team contracts are excluded because their credits accrue to the
team recipient and `MeritCredit` records no submitter, so no team member may
read team-staged media. This also matches what the member contract-detail
projection already exposes (it filters credits to
`RecipientID == playerID`), keeping grant authorization and the discovery
surface consistent.

## Business outcome

- `GET /api/v1/missions/contracts/{contract_id}` member projection: a
  `pending_credits[]` entry staged under the caller's own `recipient_id`
  includes `media_uri`; the current scoping to the caller's own credits is
  preserved, so teammates' credits still arrive without it. The reviewer
  projection is unchanged.
- `POST /api/v1/missions/contracts/{contract_id}/evidence/media-url`: an
  active roster member (`contract.CanSubmitEvidence`-equivalent rule) may
  obtain a read grant only when the `media_uri` is recorded on a pending
  credit of that contract staged under their own player `recipient_id`.
  Requests for media not staged to them — including any team-staged media —
  resolve `403 FORBIDDEN`; unknown or foreign `media_uri` keeps `422
  EVIDENCE_MEDIA_INVALID`. Reviewer (`admin`/`moderator`) behavior is
  unchanged — reviewers may read any contract media.
- No new routes, no schema migration: `media_uri` already exists on
  `MeritCredit` / pending credits.

## Acceptance scenarios

- Member detail returns the caller's own pending credit WITH `media_uri`;
  a teammate's pending credit does not surface `media_uri`; the reviewer
  still sees every staged credit with `media_uri`.
- Member `media-url` grant for media recorded on their own staged credit
  returns `200` with `download_url`.
- Member `media-url` grant for another member's staged media, or for an
  arbitrary contract-prefix object not staged to them, returns `403`.
- Unknown, nonexistent, or foreign-prefix `media_uri` returns `422`
  `EVIDENCE_MEDIA_INVALID` for every caller class.
- Credits already adjudicated away are no longer pending — member readback
  of them is denied (`403`); states that close evidence preserve the
  existing grant rules.

## Risk Classification

**L3** — authorization boundary change on a public API route plus a member
projection change. Requires BDD examples, per-layer RED/GREEN/BLUE, security
validation, coverage, mutation probe, critical E2E, and independent
`portfolio-security` review before consolidation.

## Non-Goals

- No new routes, no schema migration, no persistence change.
- No change to reviewer projection or reviewer read grants.
- No change to upload grants, confirmation, submit, or adjudication rules.
- No consumer/gateway work — Wave 2 (consumer) belongs to the other
  repository in the portfolio plan.

## Rollback

Rollback is code-only: restoring the member projection strip and the
reviewer-only grant check reverts the behavior; no data rewrite is needed.
