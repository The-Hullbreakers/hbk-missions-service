---
change_id: CHG-0078
artifact: security-review
status: resolved
updated: 2026-12-05
---

# CHG-0078 — Security review

role: authenticated member (newly authorized for own-evidence readback),
admin/moderator reviewer (unchanged)

trust_boundary: session -> HTTP `evidence/media-url` ->
`RequestEvidenceReadHandler` (application) -> `MissionContract` pending
credits (domain) -> evidence object store read grant

## Risk

Widening `POST /api/v1/missions/contracts/{contract_id}/evidence/media-url`
from reviewer-only to members introduces an object-access authorization
boundary: a member must only ever obtain a presigned GET for evidence that
is (a) under the contract's own prefix, (b) recorded on a pending credit
staged under the caller's own player recipient, and (c) still pending —
never a teammate's media, team media, adjudicated-away media, or arbitrary
stored objects.

## Review outcome (portfolio-security, main Devin session 2026-12-05)

- Decided boundary: **solo-only member readback** (user approval recorded
  in change.md). Team contracts are excluded because credits accrue to the
  team recipient and `MeritCredit` carries no submitter field — there is no
  attribution to scope a member grant to, so the safe rule is denial.
- Consistency confirmed with the discovery surface: the member contract
  detail only ever surfaces `media_uri` on credits filtered to
  `RecipientID == playerID`, exactly the set the grant authorizes.
- Ordering confirmed: authorization (`CanSubmitEvidence`) -> prefix
  validation (`NewMediaURI`) -> staged-credit gate (`CanReadOwnEvidence`)
  -> existence (`Exists`). A member probing a stored-but-unstaged or
  nonexistent contract-prefix object receives `403` before any existence
  signal — no oracle. Pinned by
  `TestRequestEvidenceReadHandler_MemberDeniedUnstagedPhantom`.
- Reviewer path unchanged (any contract media); outsider/departed member
  `403`; unknown/foreign URI `422 EVIDENCE_MEDIA_INVALID`; terminal-state
  guard denies readback of adjudicated-away credits.
- No IAM, bucket policy, CORS, route, or schema change; presigned GET
  expiry unchanged.
- Mutation probes killed: removed staged-credit gate, existence-oracle
  reorder, `media_uri` strip, dropped recipient check.

## Residual notes

- Members can now hold short-lived presigned GETs for their own staged
  evidence while a contract is `IN_PROGRESS` or `PENDING_VALIDATION` —
  intended behavior.
- A team member can still know a team media URI from the confirmation echo;
  the grant denies redemption, consistent with the projection hiding it.
