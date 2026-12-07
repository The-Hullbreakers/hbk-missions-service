---
change_id: CHG-0083
artifact: design
status: archived
updated: 2026-12-06
---

# Design — Contract evidence gallery

## Model

New value object (domain, `evidence_media.go`):

```go
type EvidenceMedia struct {
    MediaURI     MediaURI
    ObjectiveID  string
    UnitID       string
    RecipientID  string
}
```

`MissionContract` gains `evidenceMedia map[string]EvidenceMedia` keyed by
`string(MediaURI)`. It is the contract's record of *attached* evidence —
media staged onto a confirmation — as distinct from:

- `pendingCredits`: adjudication work-in-progress (drains on verdict);
- `retracted`: the durable denial set (grows, never shrinks);
- `rejectedUnits`: audit of verdict-rejected units.

## Invariants

| Event | Manifest effect |
| --- | --- |
| `confirm()` stages a credit with `MediaURI` | record entry (dedup by uri) |
| `RemoveEvidence(uri)` | drop entry (uri already in `retracted`) |
| `ReplaceEvidence` | drop old entry, record new entry |
| `applyVerdict` rejects unit | drop uri only when no surviving pending credit still carries it (credits may share an object) |
| `Approve` / `Reject` / terminal transitions | kept — evidence history (REQ-MCF-005) |

The manifest never holds a retracted URI by construction; a staged
`Removed` credit is never re-derived into it (legacy derivation skips
`Removed`).

## Read rule

```go
CanReadContractEvidence(identity, uri) =
    c != nil &&
    IncludesPlayer(identity.PlayerID()) && !IsDeparted(identity.PlayerID()) &&
    manifest[uri] exists && !EvidenceRemoved(uri)
```

No state check: the manifest is evidence history, readable in any
lifecycle state including all terminal states. The `!EvidenceRemoved`
guard is defense-in-depth for legacy rows whose manifest could carry a
retracted URI.

`CanReadOwnEvidence` is removed (clean rename): its two callers
(application member gate, domain tests) move to the new rule. No other
production or test code references it.

## Persistence

- Item attribute `EvidenceMedia`: `L` of `M{media_uri, objective_id,
  unit_id, recipient_id}` — same shape family as `PendingCredits`.
- `contractItem` writes it when non-empty; `mapToContract` rehydrates via
  `RestoreEvidenceMedia` (union into the derived set).
- `SaveEvidenceRemoval` adds `EvidenceMedia = :evidence_media` to its
  focused update so flag-only removals cannot strand manifest entries.

## Authorization gate order (unchanged)

1. reviewer role OR `CanSubmitEvidence` (roster + not departed) → 403
2. `NewMediaURI` prefix/shape → 422
3. member: `CanReadContractEvidence` → 403
4. `EvidenceRemoved` → 422 (reviewer path reachability; members already
   denied at 3)
5. object `Exists` → 422
6. `PresignRead` → 200

A member probing an unattached object, a retracted URI, or anything off
the manifest gets the identical `403` — existence and removal state never
leak to members.

## Projection

`contractDetail.EvidenceMedia []detailEvidenceMedia` with `omitempty`
(omitted when empty, matching `invitations` convention);
`memberContractDetail` does not touch the field.
