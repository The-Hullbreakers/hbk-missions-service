---
change_id: CHG-0083
artifact: delta
status: archived
updated: 2026-12-06
---

# Delta — Contract evidence gallery for members in any state

## What Is Changing

### Domain

- `MissionContract` maintains an attached-evidence manifest — a deduped
  set of `EvidenceMedia{media_uri, objective_id, unit_id, recipient_id}`
  keyed by `media_uri`.
- `confirm()` records a manifest entry when the staged credit carries a
  `MediaURI`.
- `RemoveEvidence` drops the URI from the manifest (it also stays in the
  durable retraction set).
- `ReplaceEvidence` swaps the manifest entry old→new.
- `applyVerdict` drops a rejected unit's URI when no surviving pending
  credit still references it.
- `Reject` and other transitions keep the manifest as evidence history
  (REQ-MCF-005).
- `AttachedEvidence()` returns the entries in deterministic (media_uri)
  order; `RestoreEvidenceMedia` rehydrates persisted entries.
- `NewMissionContractFromState` derives manifest entries from staged
  credits carrying a live `MediaURI`, so rows written before the manifest
  attribute existed remain consistent.
- `CanReadOwnEvidence` is replaced by `CanReadContractEvidence(identity,
  uri)`: an active roster member (`IncludesPlayer && !IsDeparted`) may
  read any manifest URI that is not retracted, in ANY contract state —
  terminal included. `CanReadOwnEvidence` is renamed cleanly; its solo-
  and-non-terminal semantics are retired.

### Application

- `RequestEvidenceReadHandler` member path authorizes via
  `CanReadContractEvidence`. Gate order is preserved — caller authority
  before URI validation before manifest ownership before the retracted
  and existence checks — so a member probing teammate-shaped, retracted,
  or unattached references still sees the same `ErrCallerNotAuthorized`,
  and unknown/foreign references keep `ErrEvidenceMediaInvalid`.
- Reviewer path unchanged.

### Interface (HTTP)

- `contractDetail` gains `evidence_media: [{media_uri, objective_id,
  unit_id, recipient_id}]` populated from `AttachedEvidence()`; omitted
  when empty per projection conventions.
- `memberContractDetail` leaves `evidence_media` intact — members see the
  full attached-evidence gallery of their own contract.

### Infrastructure

- The contract item persists `EvidenceMedia` as a list of maps mirroring
  the `PendingCredits`/`RetractedEvidence` attribute patterns;
  `mapToContract` rehydrates it.
- `SaveEvidenceRemoval` (the focused flag-only write) additionally writes
  `EvidenceMedia` so a removal cannot strand a manifest entry.

## MODIFIED

`canonical_action: modify` against
`specs/capabilities/mission-contract-fulfillment/spec.md`:

- **REQ-MCF-007** (caller authority) — media read authority for members
  is re-scoped from "own pending credit" to "contract-attached evidence":
  an active roster member reads any manifest URI not retracted.
- **REQ-MCF-016** (read grant) — member readback is contract-scoped:
  media staged under a teammate or the team recipient is readable in any
  lifecycle state; unattached objects and retracted URIs stay denied
  (`403` member / `422` reviewer) and unknown or foreign references stay
  `422 EVIDENCE_MEDIA_INVALID`. SCN-MCF-MEDIA-READ-DENIED (formerly
  SCN-0078-MEDIA-READ-FOREIGN-CREDIT / SCN-0078-MEDIA-READ-TEAM-DENIED)
  is replaced by the member-can-read attached-evidence scenarios below.
- **REQ-MCF-022** (contract detail) — both projections expose
  `evidence_media`; the member projection no longer restricts evidence
  visibility to own-recipient pending credits.

## BDD Scenarios

### SCN-MCF-MEDIA-READ-MEMBER — Member reads contract-attached evidence

Given `player-2` staged `evidence/contract-1/abc` on a shared contract,
when roster member `player-1` requests a media read grant for it, then
the response is `200` with a `download_url`.

### SCN-MCF-MEDIA-READ-ANY-STATE — Attached evidence readable in any state

Given a contract whose media is attached to a staged credit, when the
contract is `COMPLETED` (or any other state) and an active roster member
requests a read grant, then the response is `200`.

### SCN-MCF-MEDIA-READ-DENIED — Unattached or retracted media denied

Given a `media_uri` under the contract prefix that was never staged —
or that was retracted — when an active roster member requests a read
grant, then the response is `403 FORBIDDEN`; a reviewer requesting the
retracted reference still sees `422 EVIDENCE_MEDIA_INVALID`.

### SCN-MCF-MEDIA-READ-INVALID — Invalid reference unchanged

Given a `media_uri` under a foreign contract prefix or one that resolves
to no stored object, when any caller requests a read grant, then the
response is `422 EVIDENCE_MEDIA_INVALID`.

### SCN-MCF-MEDIA-READ-OUTSIDER — Outsider and departed denied

Given a caller outside the roster without a privileged role, or a member
who already departed, when they request a media read grant, then the
response is `403 FORBIDDEN`.

### SCN-MCF-DETAIL-GALLERY — Detail exposes the evidence gallery

Given a contract with attached evidence — including media staged under a
teammate or team recipient — when a member or reviewer reads
`GET /contracts/{id}`, then `evidence_media` lists every attached entry
with `media_uri`, `objective_id`, `unit_id`, and `recipient_id`;
verdict-rejected units and retracted media are absent.

### SCN-MCF-GALLERY-DURABLE — Manifest survives adjudication and reload

Given attached evidence on a contract, when the contract is saved,
approved with or without a verdict, or rejected, and reloaded, then the
manifest keeps the surviving entries — rejected units' URIs dropped,
retracted URIs dropped, everything else preserved as evidence history.

## HTTP Boundary Changes

- `POST .../evidence/media-url` — member authorization widened from
  own-recipient pending credits to the contract manifest; status codes
  unchanged (`200` / `403` / `422`).
- `GET .../contracts/{contract_id}` — `evidence_media` array added to both
  projections; omitted when empty.

## Error Vocabulary

No new sentinels or public codes: reuses `ErrCallerNotAuthorized` (403
`FORBIDDEN`) and `ErrEvidenceMediaInvalid` (422 `EVIDENCE_MEDIA_INVALID`).

## Non-Goals

- No change to reviewer read scope or reviewer detail beyond the new
  field.
- No un-restriction of retracted media — retraction stays durable.
- No change to who may submit, remove, replace, or adjudicate evidence.
- No consumer work (hbk-web-app CHG-217).
