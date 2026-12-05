---
change_id: CHG-0078
artifact: canonical-delta
status: drafted
updated: 2026-12-05
---

# Canonical Delta — mission-contract-fulfillment

## ADDED

None — the change widens visibility of data the capability already stores.

## MODIFIED

### REQ-MCF-007 — Confirm evidence only within caller authority

Media read grants no longer require `admin`/`moderator` unconditionally. An
active roster member may obtain a read grant for a `media_uri` recorded on a
pending credit of that contract staged under their own player `recipient_id`
— solo contracts only; team contracts are excluded because their credits
accrue to the team recipient. Any other member request resolves `403
FORBIDDEN`. Reviewer access is unchanged.

### REQ-MCF-016 — Read grant for stored evidence media

`POST /api/v1/missions/contracts/{contract_id}/evidence/media-url` accepts
`{"media_uri": "..."}` and returns `200` with `{"download_url"}` when either:

- the caller holds `admin` or `moderator` and the `media_uri` belongs to this
  contract and exists — unchanged reviewer path; or
- the caller is an active roster member and the `media_uri` is recorded on a
  pending credit of that contract staged under the caller's own player
  `recipient_id`, and the object exists. Member readback is solo-only: team
  contract credits are staged under the team `recipient_id` and
  `MeritCredit` has no submitter field, so no team member qualifies.

A roster member requesting media not staged under their own player
recipient — including media staged under a teammate's recipient, any
team-staged media, or any contract-prefix object that was never staged to
them — receives `403 FORBIDDEN`; a caller outside the roster without a
privileged role receives `403 FORBIDDEN`; an unknown or foreign `media_uri`
resolves `422` with `EVIDENCE_MEDIA_INVALID` for every caller class. A
`media_uri` left behind by adjudication is no longer pending, so member
readback of it is denied.

#### SCN-MCF-MEDIA-READ-REVIEWER — Moderator opens the media

Unchanged: given a credit recorded `media_uri` for `contract-1`, when a
moderator requests a media read grant for it, then the response is `200`
with a short-lived `download_url`.

#### SCN-0078-MEDIA-READ-OWN — Member reads back own staged media

Given `player-1` staged evidence whose `media_uri` is recorded on their own
pending credit, when `player-1` requests a media read grant for it, then the
response is `200` with a `download_url`.

#### SCN-0078-MEDIA-READ-FOREIGN-CREDIT — Member cannot read another member's media

Given a roster member requests a `media_uri` that is not recorded on a
pending credit staged under their own player `recipient_id` — including
media staged under a teammate's recipient, any media staged under a team
recipient, or any contract-prefix object that was never staged to them —
when the request is evaluated, then the response is `403` `FORBIDDEN`.

#### SCN-0078-MEDIA-READ-TEAM-DENIED — No member readback on team contracts

Given an active member of a team contract whose staged credits all carry the
team `recipient_id`, when that member requests a media read grant, then the
response is `403` `FORBIDDEN`; a moderator requesting the same reference
still receives `200`.

#### SCN-0078-MEDIA-READ-INVALID — Invalid reference unchanged

Given a `media_uri` under a foreign contract prefix, or one that resolves
to no stored object, when any caller requests a read grant, then the
response is `422` `EVIDENCE_MEDIA_INVALID`.

### REQ-MCF-022 — Read own contract detail

The member projection keeps its scoping — `pending_credits` filtered to the
caller's own `recipient_id` and `rejected_units` filtered the same way — but
the caller's own staged credits now retain `media_uri` so the member can
open the evidence read-grant flow. Credits staged under another recipient
still surface no `media_uri`; reviewers see the full projection unchanged.

#### SCN-0078-DETAIL-OWN-MEDIA — Member sees own evidence reference

Given a contract whose pending credit is staged under `player-1`, when
`player-1` requests `GET /contracts/{id}`, then the member projection lists
that pending credit WITH its `media_uri`; credits staged under other
recipients still arrive without `media_uri`, and the reviewer projection is
unchanged.

## REMOVED

None — the reviewer-only sentence of REQ-MCF-016 is narrowed by the member
readback rule above rather than deleted.

## HTTP Boundary Changes

- `GET /api/v1/missions/contracts/{contract_id}` — member projection:
  `pending_credits[]` staged under the caller's `recipient_id` carry
  `media_uri`.
- `POST /api/v1/missions/contracts/{contract_id}/evidence/media-url` —
  `200 {download_url}` also for an active roster member reading media
  staged under their own player `recipient_id` (solo contracts); `403` for
  media not staged to them — including all team-staged media; `422
  EVIDENCE_MEDIA_INVALID` unchanged for unknown/foreign references.

## Error Vocabulary

- `FORBIDDEN` (403) — member requested media not staged under their own
  player recipient (including team-staged media), or caller outside the
  roster without a privileged role.
- `EVIDENCE_MEDIA_INVALID` (422) — unknown, foreign-prefix, or nonexistent
  `media_uri`; unchanged semantics.
