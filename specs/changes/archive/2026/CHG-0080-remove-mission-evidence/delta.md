---
change_id: CHG-0080
artifact: delta
status: archived
updated: 2026-12-05
---

# Delta — Remove staged mission evidence media

## What Is Changing

### Domain

- `MeritCredit` gains `Removed bool` — set when the attached evidence
  media is retracted while the credit is still staged.
- `MissionContract.RemoveEvidence(uri)` marks the pending credit carrying
  `uri` as removed: requires `IN_PROGRESS` (`ErrContractNotInProgress`)
  and a pending credit with that `MediaURI` and `Removed == false`
  (`ErrEvidenceMediaInvalid` otherwise); keeps `MediaURI` for audit.
- `MissionContract.EvidenceRemoved(uri)` reports whether a pending credit
  records `uri` as removed.
- `hasStagedEvidence` ignores credits with `Removed == true` — removed
  media cannot satisfy the submit review bar.
- `CanReadOwnEvidence` never qualifies a removed reference.
- `PendingCredits` keeps returning the credit with `Removed` set.

### Application

- New `RemoveEvidenceHandler`: Get contract → `canAdjudicate`
  (`ErrCallerNotAuthorized`) → `NewMediaURI` validation of the
  reconstructed `evidence/{contract_id}/{object_id}` reference →
  `contract.RemoveEvidence` → `writer.Save(contract)` →
  `EvidenceObjectRemover.Delete(uri)`. Flag+persist commits first; a
  failed blob delete is reported through an injected reporter callback
  and the use case still returns success.
- `RequestEvidenceReadHandler` rejects a `media_uri` recorded as removed
  on a pending credit (`ErrEvidenceMediaInvalid`) before the member
  staged-credit gate and before any object-existence check.
- New port `EvidenceObjectRemover.Delete(uri)` folded into
  `EvidenceBlobStore`.

### Interface (HTTP)

- New `DELETE /api/v1/missions/contracts/{contract_id}/evidence/{object_id}`
  → `204 No Content`; error mapping reuses `403 FORBIDDEN` and `422` +
  `PublicCode` (`EVIDENCE_MEDIA_INVALID`, `CONTRACT_NOT_IN_PROGRESS`).
- `detailCredit` gains `removed,omitempty`; member and reviewer
  projections both expose it.

### Infrastructure / Composition / Deployment

- `pendingCreditsToAttribute`/`pendingCreditsFromItem` persist `Removed`
  on the contract item; `creditItem` persists it on the ledger item.
- `s3.EvidenceStore.Delete` issues `DeleteObject` (treats not-found as
  success).
- Composition wires `RemoveEvidenceHandler` and registers the route next
  to the other evidence routes; `template.yaml` gains the matching
  `RouteKey` on the existing AWS_PROXY integration.

## ADDED

- **REQ-MCF-028 — Remove staged evidence media** (proposed canonical id):
  while a contract is `IN_PROGRESS`, a roster member or `admin`/
  `moderator` may retract an uploaded evidence object; the staged credit
  keeps its media reference marked `removed`, which withdraws it from the
  review-evidence bar and from every read-grant path while the credit
  itself remains staged for adjudication.

## MODIFIED

`canonical_action: modify` against
`specs/capabilities/mission-contract-fulfillment/spec.md`:

- **REQ-MCF-007** (caller authority) — the same roster-or-privileged
  authority that guards evidence submission now guards evidence removal.
- **REQ-MCF-016** (read grant) — a `media_uri` recorded `removed` on a
  pending credit resolves `422 EVIDENCE_MEDIA_INVALID` for every caller
  class before object existence is consulted.
- **REQ-MCF-019** (submit for review) — only non-removed media references
  satisfy the staged-evidence bar.
- **REQ-MCF-022** (contract detail) — `pending_credits` entries expose
  `removed` when set, in member and reviewer projections.
- **REQ-MCF-018** (evidence store adapter) — the adapter contract
  additionally covers object deletion.
- HTTP contract lines — new `DELETE .../evidence/{object_id}` route.

## BDD Scenarios

### SCN-0080-REMOVE — Authorized caller retracts staged media

Given an `IN_PROGRESS` contract with a pending credit carrying
`evidence/contract-1/obj-1`, when a roster member (or `admin`/
`moderator`) issues `DELETE`, then the credit records `removed: true`
with `media_uri` preserved, the contract is persisted, the stored object
is deleted, and the response is `204`.

### SCN-0080-REMOVE-AUTH — Outsider cannot remove

Given `player-9` outside the roster holding no privileged role, when they
DELETE the object's reference, then the response is `403 FORBIDDEN` and
nothing changes.

### SCN-0080-REMOVE-STATE — Removal requires an in-progress contract

Given a contract in `ACCEPTED`, `PENDING_VALIDATION` or a terminal state,
when an authorized caller DELETEs a staged media reference, then the
response is `422 CONTRACT_NOT_IN_PROGRESS`.

### SCN-0080-REMOVE-INVALID — Unknown or spent references are rejected

Given no pending credit carries the referenced media — including
unknown, foreign, traversal-shaped, empty, or already-removed references
— when DELETE is issued, then the response is `422
EVIDENCE_MEDIA_INVALID`; a repeated DELETE of a just-removed object
resolves identically.

### SCN-0080-REMOVE-READBACK — Removed media grants no read

Given a pending credit marked `removed`, when any caller requests a
`media-url` grant for that reference, then the response is `422
EVIDENCE_MEDIA_INVALID` without consulting object storage.

### SCN-0080-REMOVE-SUBMIT — Removed media does not clear the review bar

Given an `IN_PROGRESS` contract whose only media-backed staged credit is
marked `removed`, when a member submits for review, then the response is
`422 EVIDENCE_REQUIRED` and the contract stays `IN_PROGRESS`.

### SCN-0080-DETAIL-REMOVED — Detail exposes the removed flag

Given a staged credit marked `removed`, when the member or a reviewer
reads the contract detail, then its `pending_credits` entry carries
`removed: true` alongside the preserved `media_uri`.

### SCN-0080-REMOVE-DURABLE — The flag survives persistence and approval

Given a removed staged credit, when the contract is saved and reloaded,
then `removed` is restored; when the contract is later approved, the
materialized ledger item carries `removed: true` for audit.

### SCN-0080-REMOVE-HYGIENE — Blob delete failure still removes

Given flag+persist succeeded, when the object delete fails, then the
failure is logged and the use case still returns success — the persisted
`removed` flag already blocks every read path.

## HTTP Boundary Changes

- `DELETE /api/v1/missions/contracts/{contract_id}/evidence/{object_id}`
  — new route; `204` success, `401` unauthenticated, `403 FORBIDDEN`,
  `422 EVIDENCE_MEDIA_INVALID` / `CONTRACT_NOT_IN_PROGRESS` /
  `CONTRACT_NOT_FOUND`.
- `GET /api/v1/missions/contracts/{contract_id}` — `pending_credits[]`
  gains optional `removed`.
- `POST .../evidence/media-url` — removed references now resolve `422`.

## Error Vocabulary

No new sentinels or public codes: reuses `ErrCallerNotAuthorized` (403
`FORBIDDEN`), `ErrContractNotInProgress` (422 `CONTRACT_NOT_IN_PROGRESS`),
`ErrEvidenceMediaInvalid` (422 `EVIDENCE_MEDIA_INVALID`) and the existing
`CONTRACT_NOT_FOUND` / `EVIDENCE_REQUIRED` codes.

## Non-Goals

- No new authorization model, roles, or gateway/nginx changes (the
  existing prefix route already covers the path).
- No rejection of the staged merit credit — removal withdraws the media,
  not the claim; adjudication semantics are unchanged.
- No retroactive cleanup of already-adjudicated credits or blobs.
- No consumer (hbk-web-app CHG-211) code in this repository.
