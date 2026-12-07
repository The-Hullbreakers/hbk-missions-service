---
change_id: CHG-0085
artifact: design
status: archived
updated: 2026-12-07
---

# Design — Issue evidence thumbnail upload and read grants

## Domain

- `MediaURI.Thumbnail()` returns the derived thumbnail reference: the
  parent URI plus the `.thumb` suffix (`evidence/{cid}/{oid}.thumb`). The
  suffix keeps the object id single-segment, so the derived reference
  still validates under `NewMediaURI` for the same contract. One shared
  rule serves the upload grant, the read grant, and removal.
- `MediaURI.IsThumbnail()` reports the reserved `.thumb` suffix. The
  suffix is reserved at the attach boundaries — `confirm` and
  `ReplaceEvidence` reject `.thumb` references with
  `ErrEvidenceMediaInvalid`, and `attachEvidence`/`RestoreEvidenceMedia`
  silently skip them — so no caller-named evidence URI can collide with a
  parent's derived thumbnail key (security finding L1).
- `AllowedThumbnailType(contentType)` admits `image/*` only — thumbnails
  are previews, never video containers.
- `ErrInvalidEvidenceVariant` — the use-case rejection for an unknown
  `media-url` variant; the interface maps it to `400` `BAD_REQUEST`, the
  same invalid-input response the API returns for malformed bodies.

## Application

- `EvidenceThumbnailMaxBytes = 512 * 1024` bounds thumbnail uploads; it
  is a fixed product bound, not a deployment parameter.
- New `RequestEvidenceThumbnailHandler` mirrors the upload-grant flow:
  `reloadContract` → `canAdjudicate` → `ContractInProgress` →
  `NewMediaURI` (contract-owned parent) → `.thumb` parent rejected →
  `AllowedThumbnailType` → size bound → member manifest gate → retraction
  check → parent `Exists` → write-once `.thumb` check →
  `PresignUpload(uri.Thumbnail(), contentType, EvidenceThumbnailMaxBytes)`.
  Hardening added during security repair (finding M1):
  - The contract read uses `reloadContract` so a stale snapshot cannot
    mint a grant against media a committed removal detached.
  - Members may only thumbnail manifest-attached evidence
    (`CanReadContractEvidence` on the parent, identical to the read
    grant's member gate); unattached and retracted references resolve the
    same `ErrCallerNotAuthorized` before storage is consulted, so members
    cannot probe contract-prefix keys. Privileged reviewers bypass the
    manifest gate only — mirroring upload-url, where `canAdjudicate`
    admits admin/moderator without attachment semantics.
  - Retracted media is denied for every caller
    (`ErrEvidenceMediaInvalid`).
  - The parent object must exist in storage
    (`EvidenceObjectExistence.Exists`) — grants never mint an overwrite
    target for a phantom parent.
  - Thumbnails are write-once: a stored `.thumb` key rejects a second
    grant with `ErrEvidenceMediaInvalid`, so a teammate cannot overwrite
    shared-media thumbnails and no new error contract is needed.
- `EvidenceObjectExistence` — the focused `Exists(uri)` port the handler
  consumes; `EvidenceObjectReader` and `EvidenceObjectStore` now embed it
  (no signature change).
- `RequestEvidenceReadHandler.Handle` gains a `variant` parameter
  (`""`/`"original"`/`"thumbnail"`). The existing gate order is
  preserved: caller authority → parent `NewMediaURI` → member manifest
  gate → retraction check — always evaluated on the parent. For
  `"thumbnail"` the existence check and `PresignRead` then target the
  derived key, and `media_kind` is filled from `Stat(parent)`.
- `EvidenceObjectStatter` — a focused port `Stat(uri) (ObjectStat,
  error)` returning `{Exists, ContentType}`; `EvidenceBlobStore` embeds
  it. `Exists`'s signature is untouched. A nil or non-statter store on
  the thumbnail path resolves `ErrEvidenceMediaInvalid` like a nil
  reader; a missing parent stat simply omits `media_kind`.
- Removal: `deleteBestEffort` deletes `uri` then `uri.Thumbnail()`, each
  failure reported through the existing reporter. In `deleteUnstaged`,
  the thumbnail delete runs BEFORE the parent delete and its error
  propagates — a failure leaves the parent object in place, so the
  caller's retry re-enters and finishes the pair; S3 deletes are
  idempotent.

## Interface (HTTP)

- `evidence_thumbnail.go` — thin handler, same error mapping as
  `evidence_upload.go` (`ErrCallerNotAuthorized`→403,
  `ErrMediaTypeNotAllowed`→400, else 422 + `PublicCode`); `201` with
  `{"upload_url", "thumbnail_uri"}`.
- `evidence_read.go` — request gains `variant`, response gains
  `media_kind` (`omitempty`); `ErrInvalidEvidenceVariant` → `400`.
- `errors.go` — `ErrInvalidEvidenceVariant` maps to `BAD_REQUEST`.

## Infrastructure / Composition / Template

- `s3.EvidenceStore.Stat` — `HeadObject`; `types.NotFound` →
  `ObjectStat{}`, success → `ContentType`.
- `composition.NewServer` wires `RequestEvidenceThumbnailHandler` on
  `cfg.Evidence` (both the existence and presigner ports) and registers
  the route behind `auth.Authenticate`.
- `template.yaml` adds `MissionsEvidenceThumbnailRoute` beside the other
  evidence routes (same `*RouteProps` anchor).

## Test strategy

- Unit (tests/unit/missions/domain, application): derivation rule; grant
  issuance and every rejection; variant authorization on the parent for
  member and reviewer; missing thumbnail; `media_kind` from the parent
  `Stat`; removal deleting both keys on both paths.
- Boundary (tests/integration/http): the new route's contract and the
  `variant`/`media_kind` wire fields, doubles behind real middleware.
- Infrastructure (tests/integration/infrastructure/s3): `Stat` content
  type and phantom behavior; presigned PUT → GET round-trip on a `.thumb`
  key against LocalStack.
- E2E (tests/integration/composition): evidence attach → thumbnail grant
  → unattached/write-once/video/foreign rejections → member/reviewer
  `variant=thumbnail` read → removal deletes both keys, on DynamoDB
  Local + blob fake; plus dedicated containers
  (`chg-0085` compose project, ports 18085/14585).

## Security repair (2026-12-07, independent review FINDINGS)

- **M1 (Medium, fixed):** thumbnail-url minted PUT grants for any
  caller-chosen `media_uri` under the contract prefix; enumerable
  `media_uri`s let a roster member overwrite a teammate's deterministic
  `.thumb` key. Repaired by the gates above (manifest gate for members,
  retraction denial, parent existence, write-once); member/reviewer
  semantics mirror upload-url exactly.
- **L1 (Low, fixed):** `.thumb`-suffixed references were admissible as
  evidence `media_uri` and could collide with a parent's derived key.
  Repaired by reserving the suffix at the attach/confirm/replace
  boundaries and in manifest restore.
- **L2 (advisory, residual):** presigned PUTs rely on the declared size
  bound, not S3 POST policies — identical to the existing upload-url
  grant; recorded as accepted residual risk, no scope expansion.
- **Info findings:** documented residual risks consistent with existing
  upload-url semantics.
