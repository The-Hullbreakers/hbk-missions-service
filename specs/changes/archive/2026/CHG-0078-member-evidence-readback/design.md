---
change_id: CHG-0078
artifact: design
status: drafted
updated: 2026-12-05
---

# Design — Member evidence readback on own staged credits

## Domain

- `internal/missions/domain/mission_contract.go`: add
  `CanReadOwnEvidence(identity CallerIdentity, uri MediaURI) bool`. It
  reports whether an active roster member (`CanSubmitEvidence` rule) has the
  given reference recorded on a `pendingCredits` entry staged under the
  caller's own player `RecipientID` (`credit.RecipientID ==
  identity.PlayerID()`). Member readback is **solo-only** — the decided
  trust boundary (user approval, main Devin session 2026-12-05, after
  security review): team credits accrue to the team recipient and
  `MeritCredit` has no submitter field, so no team member qualifies. This
  matches the member detail projection's `RecipientID == playerID` filter,
  keeping grant authorization consistent with the discovery surface.
  Terminal contracts qualify nothing: credits already adjudicated away are
  denied. Reviewer access stays an application-layer decision on top of
  this rule.

## Application

- `internal/missions/application/request_evidence_read.go`: widen
  `Handle`. Order of checks:
  1. `contracts.Get(contractID)` — unchanged.
  2. Authorization gate: caller must be a reviewer (`admin`/`moderator`)
     or satisfy `contract.CanSubmitEvidence(identity)`; otherwise
     `ErrCallerNotAuthorized` (403) — outsiders rejected before media
     validation, same as today.
  3. `domain.NewMediaURI(mediaURI, contract.ContractID)` — unchanged
     foreign/empty rejection (`ErrEvidenceMediaInvalid`, 422).
  4. Member-only gate: non-reviewers additionally require
     `contract.CanReadOwnEvidence(identity, uri)`; otherwise
     `ErrCallerNotAuthorized` (403). This check precedes `Exists`, so a
     member cannot probe object existence under the contract prefix.
  5. `objects.Exists` / `PresignRead` — unchanged; a staged reference to a
     missing object still resolves `ErrEvidenceMediaInvalid` (422).

## Interface (HTTP)

- `internal/missions/interface/http/contract_detail_member.go`: stop
  blanking `MediaURI` on the caller's own staged credits. The existing
  scoping (`credit.RecipientID == playerID`, `rejected_units` filtered the
  same way) is preserved — credits staged under other recipients never
  reach the member projection, so teammates' media stays hidden. Comment
  updated to describe the readback contract.
- `internal/missions/interface/http/evidence_read.go`: no wiring change —
  `ErrCallerNotAuthorized` already maps to 403 `FORBIDDEN` and
  `ErrEvidenceMediaInvalid` to 422; comments updated to reflect member
  readback.
- No route, request, or response shape changes; `detailCredit.MediaURI`
  keeps `omitempty`.

## Composition / infrastructure

- No changes: the same `ContractReader` and `EvidenceObjectReader` ports
  serve the widened use case; `PendingCredits()` already rehydrates staged
  credits with `MediaURI`.

## Test strategy

- TEST-0078-DOM-001 — `CanReadOwnEvidence`: own staged media → true;
  same-prefix but unstaged object → false; credit staged under a foreign
  recipient → false; outsider and departed member → false; credit no
  longer pending after adjudication → false; team contract member is
  denied the team-recipient credit → false (solo-only boundary).
- TEST-0078-APP-001 — `RequestEvidenceReadHandler`: member with own staged
  media receives a grant; member without staged media stays denied;
  member + foreign-prefix URI → `ErrEvidenceMediaInvalid`; member + staged
  reference to a missing object → `ErrEvidenceMediaInvalid`; member +
  foreign-recipient credit → `ErrCallerNotAuthorized` (defense in depth);
  real team-contract member + team-staged media → `ErrCallerNotAuthorized`;
  reviewer path unchanged (any contract media, no staged-credit
  requirement); outsider → `ErrCallerNotAuthorized`.
- TEST-0078-HTTP-001 — boundary: member media-url for own staged media →
  200 `download_url`; member media-url for unstaged/foreign-recipient and
  real team-staged media → 403; member foreign prefix → 422; reviewer
  unchanged; member contract detail lists own pending credit WITH
  `media_uri`; foreign-recipient and team-recipient credits stay hidden
  from the member projection.
- Composition E2E `TestEvidenceMediaJourney_EndToEnd` — extended: member
  readback of own staged media → 200; stored-but-unstaged contract-prefix
  object → 403; member readback still works while the contract awaits
  adjudication (`PENDING_VALIDATION`); after approve, member readback is
  denied while reviewer access is unchanged.
  `TestEvidenceMediaJourney_TeamMemberDeniedReadback` — real seeded team
  contract: both members get 403 on team-staged media, reviewer gets 200.
- Existing assertions that encode the old contract are updated to the new
  expected behavior (`TestContractDetail_MemberGetsMinimizedDetail`,
  member-denied cases re-anchored on media not staged to the caller).

## Security / cost

- Authorization change on a public route → `portfolio-security` review is
  required before consolidation (main session owns the request).
- No IAM, storage, routing, or permission changes; presigned grants keep
  their existing expiry; members can only reach references already echoed
  to them at confirmation and now surfaced on their own detail projection.
- Read-grant existence probing stays impossible for members: the
  staged-credit gate runs before `Exists`.
