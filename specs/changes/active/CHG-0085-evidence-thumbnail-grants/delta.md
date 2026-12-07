---
change_id: CHG-0085
artifact: delta
status: active
updated: 2026-12-07
---

# Delta — Issue evidence thumbnail upload and read grants

Canonical owner: `mission-contract-fulfillment`
(`REQ-MCF-007`, `REQ-MCF-014`, `REQ-MCF-016`, `REQ-MCF-028`).
`canonical_action: modify`, `change_action: create_delta`. Additive
contract only — no existing route, field, error code, or authorization
rule changes.

## ADDED

### REQ-MCF-030 — Issue an evidence thumbnail upload grant

`POST /api/v1/missions/contracts/{contract_id}/evidence/thumbnail-url`
accepts `{"media_uri", "content_type", "content_length"}` and returns
`201` with `{"upload_url", "thumbnail_uri"}`. The grant is a presigned
PUT bound to the server-derived key `evidence/{contract_id}/{object_id}.thumb`
— the thumbnail reference `MediaURI.Thumbnail()` derives from the parent
media reference in one shared rule used by the upload grant, the read
grant, and evidence removal. The declared `media_uri` must validate as a
media reference owned by this contract (`422` `EVIDENCE_MEDIA_INVALID`
otherwise); `content_type` must be `image/*` (`400` `INVALID_REQUEST`
otherwise); a declared `content_length` above the thumbnail bound
`EVIDENCE_THUMBNAIL_MAX_BYTES` (512 KiB) resolves `422` `INVALID_REQUEST`
— the exact status/code mapping `upload-url` already applies. Authority
matches `REQ-MCF-007` and the lifecycle guard matches `REQ-MCF-014`: a
non-`IN_PROGRESS` contract resolves `422` `CONTRACT_NOT_IN_PROGRESS` and
an outsider `403 FORBIDDEN`.

#### SCN-MCF-THUMB-GRANT — Member receives a bounded thumbnail grant

Given `player-1` is a roster member of an `IN_PROGRESS` contract, when
they request a thumbnail grant for `evidence/contract-1/abc` with
`content_type: image/webp`, then the response is `201` with an
`upload_url` bound to `evidence/contract-1/abc.thumb` and
`thumbnail_uri` equal to that reference.

#### SCN-MCF-THUMB-GRANT-INVALID — Parent, type, size, state, caller rejected

Given the request fails the parent-reference validation, declares a
non-image type or an oversize thumbnail, targets a non-`IN_PROGRESS`
contract, or comes from an outsider, when it is evaluated, then the
response is `422` `EVIDENCE_MEDIA_INVALID`, `400`/`422` `INVALID_REQUEST`,
`422` `CONTRACT_NOT_IN_PROGRESS`, or `403 FORBIDDEN` respectively and no
grant is issued.

## MODIFIED

### REQ-MCF-016 — Read grant for stored evidence media

`POST .../evidence/media-url` additionally accepts an optional `variant`
field: `"original"` (the default when the field is absent — identical to
today's behavior) or `"thumbnail"`; any other value resolves `400`
`BAD_REQUEST` before any contract read. For `"thumbnail"`, every
authorization gate is evaluated on the PARENT `media_uri` with identical
semantics — reviewer or the member manifest gate, then the retraction
check — and the existence check and presigned GET apply to the derived
thumbnail key `media_uri.Thumbnail()`. A missing thumbnail resolves `422`
`EVIDENCE_MEDIA_INVALID` exactly like a missing original, so clients can
fall back. The response gains an optional `media_kind` field carrying the
parent object's `Content-Type` (one extra `HEAD` only when
`variant=thumbnail`), omitted when the parent metadata cannot be read.
The thumbnail reference itself is never a manifest entry — members cannot
authorize on it directly.

#### SCN-MCF-THUMB-READ — Member reads the derived thumbnail

Given `evidence/contract-1/abc` is attached evidence and
`evidence/contract-1/abc.thumb` is stored, when an active roster member
requests `media-url` with `variant: "thumbnail"`, then the response is
`200` with a `download_url` for `abc.thumb` and `media_kind` equal to the
parent's content type.

#### SCN-MCF-THUMB-READ-DENIED — Parent gates apply unchanged

Given an unattached or retracted parent `media_uri`, when a member
requests the thumbnail variant, then the response is the same `403
FORBIDDEN` as the original variant; a reviewer on a retracted parent keeps
`422` `EVIDENCE_MEDIA_INVALID`.

#### SCN-MCF-THUMB-READ-MISSING — Missing thumbnail falls back

Given the parent is attached and authorized but no `.thumb` object is
stored, when the thumbnail variant is requested, then the response is
`422` `EVIDENCE_MEDIA_INVALID` and no grant is issued.

### REQ-MCF-028 — Remove staged evidence media

When a media object is deleted — staged media after the removal flag
commits, or an unstaged object after the tombstone check — the derived
thumbnail key `uri.Thumbnail()` is deleted as well. The thumbnail delete
carries no retraction semantics of its own; S3 deletes are idempotent, so
missing thumbnails resolve as success and retries stay safe.

#### SCN-MCF-THUMB-REMOVE — Removal deletes both objects

Given stored objects `evidence/contract-1/abc` and
`evidence/contract-1/abc.thumb`, when authorized removal of `abc` runs —
staged or unstaged — then both keys are deleted.

## REMOVED

None.

## Non-goals

- Server-side thumbnail generation: clients produce the image; the
  service only grants bounded upload/read access to the derived key.
- Manifest entries, credit payloads, or gallery projections for
  thumbnails: the `.thumb` key is a storage-level derivative, not
  evidence.
- Changes to existing `upload-url`/`media-url` default behavior, CORS, or
  bucket layout beyond the additive route.
