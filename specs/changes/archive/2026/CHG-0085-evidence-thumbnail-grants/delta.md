---
change_id: CHG-0085
artifact: delta
status: archived
updated: 2026-12-07
---

# Delta — Issue evidence thumbnail upload and read grants

Canonical owner: `mission-contract-fulfillment`
(`REQ-MCF-007`, `REQ-MCF-014`, `REQ-MCF-015`, `REQ-MCF-016`,
`REQ-MCF-028`, `REQ-MCF-029`).
`canonical_action: modify`, `change_action: create_delta`. Additive
contract — existing routes, fields, and error codes keep their meaning;
the only behavioral tightening is the reserved `.thumb` suffix and the
hardened thumbnail-grant gates recorded in REQ-MCF-030.

## ADDED

### REQ-MCF-030 — Issue an evidence thumbnail upload grant

`POST /api/v1/missions/contracts/{contract_id}/evidence/thumbnail-url`
accepts `{"media_uri", "content_type", "content_length"}` and returns
`201` with `{"upload_url", "thumbnail_uri"}`. The grant is a presigned
PUT bound to the server-derived key `evidence/{contract_id}/{object_id}.thumb`
— the thumbnail reference `MediaURI.Thumbnail()` derives from the parent
media reference in one shared rule used by the upload grant, the read
grant, and evidence removal. The declared `media_uri` must validate as a
media reference owned by this contract and must not carry the reserved
`.thumb` suffix (`422` `EVIDENCE_MEDIA_INVALID` otherwise);
`content_type` must be `image/*` (`400` `INVALID_REQUEST` otherwise); a
declared `content_length` above the thumbnail bound
`EVIDENCE_THUMBNAIL_MAX_BYTES` (512 KiB) resolves `422` `INVALID_REQUEST`
— the exact status/code mapping `upload-url` already applies. Authority
matches `REQ-MCF-007` and the lifecycle guard matches `REQ-MCF-014`: a
non-`IN_PROGRESS` contract resolves `422` `CONTRACT_NOT_IN_PROGRESS` and
an outsider `403 FORBIDDEN`.

Beyond the shared guards, the grant applies the same media gates the
read grant enforces — the contract is re-read with strong consistency
when the store supports it, then:

- A **roster member** may only thumbnail media attached to the
  contract's evidence manifest; unattached and retracted references
  resolve the identical `403 FORBIDDEN` before object storage is
  consulted, so members cannot probe contract-prefix keys. `admin`/
  `moderator` callers bypass the manifest gate (mirroring upload-url's
  `REQ-MCF-007` authority) but never the retraction and existence gates.
- Retracted media resolves `422` `EVIDENCE_MEDIA_INVALID` for every
  caller class.
- The parent object must exist in storage — a missing parent resolves
  `422` `EVIDENCE_MEDIA_INVALID`, so grants never mint phantom targets.
- Thumbnails are **write-once**: a stored `.thumb` key rejects a second
  grant with `422` `EVIDENCE_MEDIA_INVALID`, so a member cannot
  overwrite a teammate's derived thumbnail for shared media.

#### SCN-MCF-THUMB-GRANT — Member receives a bounded thumbnail grant

Given `player-1` is a roster member of an `IN_PROGRESS` contract and
`evidence/contract-1/abc` is attached evidence whose object is stored,
when they request a thumbnail grant for it with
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

#### SCN-MCF-THUMB-GRANT-GATES — Manifest, existence, write-once

Given a member requests a thumbnail for a contract-prefix `media_uri`
that is unattached or retracted, when the request is evaluated, then the
response is `403 FORBIDDEN` and storage is never consulted; given the
parent is attached but the object is missing, or the `.thumb` key is
already stored, then the response is `422` `EVIDENCE_MEDIA_INVALID`. A
reviewer receives `422` `EVIDENCE_MEDIA_INVALID` on retracted, missing,
or `.thumb`-suffixed parents but may mint a grant for any stored
contract-owned object.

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

### REQ-MCF-015 and REQ-MCF-029 — Reserved `.thumb` suffix

The `.thumb` suffix marks a server-derived thumbnail key and is reserved
at every evidence-attach boundary: `media_uri` values ending in `.thumb`
resolve `422` `EVIDENCE_MEDIA_INVALID` on confirmation (`REQ-MCF-015`)
and on replacement (`REQ-MCF-029`), and such references never enter the
evidence manifest even through persistence rehydration — so no
caller-named evidence reference can collide with a parent's derived
thumbnail key.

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
