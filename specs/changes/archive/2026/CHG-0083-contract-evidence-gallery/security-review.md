---
change_id: CHG-0083
artifact: security-review
status: resolved
updated: 2026-12-06
---

# Security Review — Contract evidence gallery

Role: authorization boundary change on
`POST /api/v1/missions/contracts/{contract_id}/evidence/media-url` and the
member contract-detail projection. Reviewer: implementing agent (record);
independent `portfolio-security` review to be requested by the main
session before consolidation per AGENTS routing — this file records the
trust-boundary evidence the gate requires.

## Boundary analysis

| Surface | Before | After |
| --- | --- | --- |
| Member media-url grant | own-recipient pending credit only, non-terminal only | any manifest URI not retracted, any state |
| Member detail | own-recipient pending credits with `media_uri` | plus `evidence_media` listing all attached entries |
| Reviewer surfaces | unchanged | unchanged |
| Upload/remove/replace/submit/adjudicate | unchanged | unchanged |

## Trust-boundary evidence

- The manifest only ever contains URIs that passed the existing
  `NewMediaURI` contract-prefix validation AND were staged onto a
  confirmation — arbitrary or foreign objects can never enter it.
- Gate order is preserved: caller authority → URI validation → manifest
  membership → retracted check → object existence. A member cannot
  distinguish "not attached", "retracted", and "teammate history" — all
  resolve `403`; object existence is never consulted for members.
- Retraction remains a hard barrier: `RemoveEvidence` drops the manifest
  entry AND records the durable retraction; `CanReadContractEvidence`
  additionally checks `EvidenceRemoved`.
- Departed members and outsiders keep `403` — the roster check runs
  before any manifest lookup.
- Presigned GETs stay ~15-minute and contract-prefix-bound; issuance is
  per request, so a member who later departs loses access at the next
  request.
- `evidence_media` exposes only references the member is now authorized
  to read anyway — no additional disclosure.

## Findings

No Critical/High anticipated. Residual (accepted): an active roster
member can read teammate evidence they did not upload — that is the
approved feature. Session/identity model, roles, and secrets are
unchanged.
