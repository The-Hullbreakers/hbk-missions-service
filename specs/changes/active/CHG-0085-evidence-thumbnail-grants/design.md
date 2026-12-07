---
change_id: CHG-0085
artifact: design
status: active
updated: 2026-12-07
---

# Design — Issue evidence thumbnail upload and read grants

## Domain

- `MediaURI.Thumbnail()` returns the derived thumbnail reference: the
  parent URI plus the `.thumb` suffix (`evidence/{cid}/{oid}.thumb`). The
  suffix keeps the object id single-segment, so the derived reference
  still validates under `NewMediaURI` for the same contract. One shared
  rule serves the upload grant, the read grant, and removal.
- `AllowedThumbnailType(contentType)` admits `image/*` only — thumbnails
  are previews, never video containers.
- `ErrInvalidEvidenceVariant` — the use-case rejection for an unknown
  `media-url` variant; the interface maps it to `400` `BAD_REQUEST`, the
  same invalid-input response the API returns for malformed bodies.

## Application

- `EvidenceThumbnailMaxBytes = 512 * 1024` bounds thumbnail uploads; it
  is a fixed product bound, not a deployment parameter.
- New `RequestEvidenceThumbnailHandler` mirrors the upload-grant flow:
  `canAdjudicate` → `ContractInProgress` → `NewMediaURI` (contract-owned
  parent) → `AllowedThumbnailType` → size bound →
  `PresignUpload(uri.Thumbnail(), contentType, EvidenceThumbnailMaxBytes)`.
  The parent object's existence is not required — clients may upload the
  thumbnail before or without confirming the original.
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
  `cfg.Evidence` and registers the route behind `auth.Authenticate`.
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
- E2E (tests/integration/composition): thumbnail grant → member/reviewer
  `variant=thumbnail` read → removal deletes both keys, on DynamoDB
  Local + blob fake; plus dedicated containers
  (`chg-0085` compose project, ports 18085/14585).
