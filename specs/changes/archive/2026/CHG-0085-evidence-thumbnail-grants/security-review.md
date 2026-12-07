---
change_id: CHG-0085
artifact: security-review
status: resolved
updated: 2026-12-07
---

# Security Review — Evidence thumbnail grants

Role: public-route addition plus authorization-boundary change on
`POST /api/v1/missions/contracts/{contract_id}/evidence/thumbnail-url`
and `.../evidence/media-url`. Reviewer: independent `portfolio-security`
review requested by the main session (verdict FINDINGS — no
Critical/High, one Medium, two Low, plus informational items); repairs
implemented and verified in commit `04f1b98`.

## Boundary analysis

| Surface | Before repair | After repair |
| --- | --- | --- |
| thumbnail-url member grant | any contract-prefix `media_uri` → `.thumb` PUT | manifest-attached parents only; unattached/retracted → `403` before storage |
| thumbnail-url reviewer grant | any contract-prefix `media_uri` → `.thumb` PUT | stored, non-retracted, non-`.thumb` parents only |
| Parent object | not required | must exist (`422` otherwise) |
| `.thumb` key | overwrite allowed | write-once (`422` when already stored) |
| `.thumb` evidence reference | admissible at attach/replace | reserved suffix — `422` at every attach boundary |

## Findings and resolution

- **M1 (Medium, fixed):** the grant minted PUTs for any caller-chosen
  `media_uri` under the contract prefix — the parent need not exist or
  be attached, and manifest-attached URIs are enumerable via the
  contract-detail projection, so a roster member could overwrite a
  teammate's deterministic `{oid}.thumb` key. Repaired: member manifest
  gate (`CanReadContractEvidence`) before storage probes, reviewer
  bypass mirroring upload-url's `REQ-MCF-007` authority, retraction
  denial for all callers, parent `Exists` requirement, write-once
  `.thumb` check, `.thumb` parents rejected, and `reloadContract` for
  manifest freshness.
- **L1 (Low, fixed):** `.thumb`-suffixed references were admissible as
  evidence `media_uri` and could collide with a parent's derived key.
  Repaired: `MediaURI.IsThumbnail` reserves the suffix — `confirm` and
  `ReplaceEvidence` reject it with `ErrEvidenceMediaInvalid`;
  `attachEvidence`/`RestoreEvidenceMedia` skip `.thumb` entries.
- **L2 (advisory, residual):** presigned PUTs rely on the declared size
  bound rather than S3 POST policies — identical to the existing
  upload-url grant; accepted residual risk, no scope expansion.
- **Info:** consistent with existing upload-url semantics; no action.

## Residual risk

Presigned PUT size enforcement stays client-declared (same as
`upload-url`); thumbnails remain 512 KiB `image/*` bounded grants on a
private bucket behind `auth.Authenticate`. No new identity, secret, or
permission surface was introduced.
