---
change_id: CHG-0083
title: Contract evidence gallery for members in any state
status: archived
validation_status: passed
final_human_approval: approved
risk: L2
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-contract-fulfillment/spec.md
change_path: specs/changes/archive/2026/CHG-0083-contract-evidence-gallery/
archive_path: specs/changes/archive/2026/CHG-0083-contract-evidence-gallery/
verified_at: pending
source_revision: f25e3f0 (origin/staging)
reviewer: pending
residual_risk: members hold short-lived presigned GETs for any
  contract-attached evidence while they remain active on the roster
  (intended); departed members lose access immediately because the grant
  is issued per request
base_commit: f25e3f0 (origin/staging)
feature_branch: feature/CHG-0083-contract-evidence-gallery
context_scope: none
context_scope_reason: single bounded backend change; canonical spec plus
  this archive are the record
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
created: 2026-12-06
updated: 2026-12-06
---

# Contract evidence gallery for members in any state

Gate 1 — complete plan, spec delta, tests, mapped production scope and
verification approved by the user in the main Devin session on 2026-12-06
through `WORKFLOW-COMMON_SDD_PORTFOLIO_CHANGE_WORKFLOW` ("portfolio plan
approved 2026-12-06, CHG-0083 + CHG-217"; the consumer track is hbk-web-app
CHG-217 and lives in its own repository). That single approval is reused
here; no further plan or RED approval is requested. Worktree
`hbk-missions-service-chg-0083` on branch
`feature/CHG-0083-contract-evidence-gallery` (base origin/staging @
f25e3f0). Session `devin-chg-0083-evidence-gallery` in the shared agent
coordination registry. No commits, pushes, merges, deploys, or PRs — the
main session owns delivery.

## Intent

A mission participant must be able to view ALL media attached as evidence
on their mission contract — including teammates' uploads on team
contracts — in ANY contract status (`ACCEPTED`, `IN_PROGRESS`,
`PENDING_VALIDATION`, `COMPLETED`, `FAILED`, `ABANDONED`, `EXPIRED`,
`CANCELLED`, `DISQUALIFIED`). Only media actually attached to an evidence
confirmation counts: unattached uploads, removed/retracted media, and
media of verdict-rejected units are excluded.

Today member readback is solo-only and non-terminal-only:
`CanReadOwnEvidence` requires the `media_uri` to sit on a pending credit
staged under the caller's own player `recipient_id` and rejects terminal
contracts, so team members can never read evidence and no member can read
after adjudication — even though `REQ-MCF-005` keeps evidence history.

## Business outcome

- The contract keeps an attached-evidence manifest — a deduped set of
  `{media_uri, objective_id, unit_id, recipient_id}` recorded when a
  confirmation stages a media-backed credit, maintained by evidence
  removal, replacement, and per-unit verdicts, and preserved as evidence
  history through terminal states.
- `POST /api/v1/missions/contracts/{contract_id}/evidence/media-url`: an
  active roster member (`IncludesPlayer && !IsDeparted`) obtains a read
  grant for any manifest `media_uri` that is not retracted, in any
  contract state. A member probing a URI not on the manifest — foreign
  recipient history, unattached objects, or retracted media — still sees
  `403 FORBIDDEN`; unknown/foreign references keep `422
  EVIDENCE_MEDIA_INVALID`. Reviewer (`admin`/`moderator`) behavior is
  unchanged.
- `GET /api/v1/missions/contracts/{contract_id}`: member and reviewer
  projections both expose `evidence_media: [{media_uri, objective_id,
  unit_id, recipient_id}]`; the member projection no longer hides
  contract-attached evidence.

## Acceptance scenarios

- A roster member of a team contract requests a `media-url` grant for
  media a teammate staged — `200` with `download_url`.
- A roster member requests a `media-url` grant for attached evidence on a
  `COMPLETED` (or otherwise terminal) contract — `200`.
- A member requests a grant for a contract-prefix object that was never
  staged, or for a retracted URI — `403 FORBIDDEN`, indistinguishable from
  teammate probing.
- An outsider without a privileged role — `403 FORBIDDEN`; a departed
  member — `403 FORBIDDEN`.
- An unknown or foreign-prefix `media_uri` — `422 EVIDENCE_MEDIA_INVALID`
  for every caller class.
- Member and reviewer contract detail both list `evidence_media` with the
  attached entries; verdict-rejected units and retracted media are absent.
- The manifest round-trips through DynamoDB save/load and survives
  adjudication writes (approve, reject, verdict).

## Risk Classification

**L2** — authorization boundary change on an existing public API route
plus a member projection change on an existing persisted aggregate.
Requires BDD examples, per-layer RED/GREEN/BLUE, scoped Gate 3, security
gate with trust-boundary evidence, coverage ≥90% affected scope, mutation
probes on the new domain logic, and `tools/validate-sdd-change.sh` green.

## Non-Goals

- No new routes, no role model changes, no gateway changes.
- No change to upload grants, confirmation, submit, or adjudication rules.
- No change to reviewer media read grants (prefix + existence).
- No retroactive manifest backfill job: `NewMissionContractFromState`
  derives entries from staged credits so rows written before the attribute
  existed still serve member readback for their live pending credits.
- No consumer (hbk-web-app CHG-217) code in this repository.

## Rollback

Rollback is code-only: restoring the recipient-scoped member rule and
dropping the `evidence_media` projection reverts the behavior; the
persisted `EvidenceMedia` attribute is additive and can remain unread.
