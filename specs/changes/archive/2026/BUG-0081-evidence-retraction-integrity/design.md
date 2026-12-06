---
change_id: BUG-0081
artifact: design
status: active
updated: 2026-12-06
---

# Design — BUG-0081

## Root Causes

- **Lost retraction record:** `EvidenceRemoved`, `CanReadOwnEvidence`, and
  the submit evidence bar all derive retraction from `pendingCredits`, a
  set adjudication drains. Nothing durable records that a URI was ever
  retracted.
- **No attach path:** the domain models confirmation as create-only;
  `confirmedUnits`/`pendingCredits` have no operation that swaps media on
  an existing staged credit.
- **Unfenced aggregate writes:** `ContractStore.Save` (and the focused
  verdict/departure puts) fence departed/dispute sets and lifecycle state
  only. Pending credits — including `removed` flags — have no optimistic
  concurrency guard, so any snapshot can overwrite a newer one.
- **Unstaged-delete TOCTOU:** the no-credit branch deletes the S3 object
  after one eventually-consistent read with no durable marker and no
  transactional link to confirmation writes.
- **Over-broad season fence:** `saveCreditBearing` guards every write that
  carries pending credits, including flag-only changes that cannot affect
  merit.
- **Retention gap:** bucket versioning is enabled but the lifecycle rule
  lacks `NoncurrentVersionExpiration`.

## Decisions

### Durable retraction set (BUG-0081-01, feeds 02/03/04)

`MissionContract` gains a `retractedEvidence` set persisted as a
`RetractedEvidence` string-list attribute, restored via
`RestoreRetractedEvidence` like `RestoreDisputes`. `RemoveEvidence` records
every flagged URI; `EvidenceRemoved` returns true when the URI is in the
set **or** flagged on a pending credit (belt for rows written before the
set existed). Approve/reject/verdict paths keep the attribute because they
still write the full contract item. `confirm`'s existing
`EvidenceRemoved(media)` guard now rejects re-staging a retracted URI
forever. Member readback and reviewer read grants consult the same domain
predicate, so terminal contracts deny retracted media too.

### Contract revision fence (BUG-0081-03)

`MissionContract` gains an unexported `revision` with `Revision()` and
`RestoreRevision` accessors (persistence bookkeeping, mirroring
`RestoreDisputes`). `contractItem` writes `Revision = loaded + 1`;
`mapToContract` restores it (absent ⇒ 0, i.e. legacy rows).

Every `Put` that rewrites the contract aggregate adds
`revisionMatch(contract.Revision())` to its condition:

```go
(attribute_not_exists(#revision) OR #revision = :revision)
```

covered in `Save` (non-terminal tx, single `PutItem`, terminal tx),
`SaveDeparture`, `SaveApproved`, and `SaveRejected`. `CommitAcceptance`
writes new rows and needs no fence. Focused `Update`-only dispute writes
do not rewrite the aggregate and keep their own fences; they intentionally
do not bump the revision.

A conditional failure on the contract put maps to a new sentinel
`domain.ErrContractWriteConflict`. Evidence handlers (`Submit`,
`Confirm`, `RemoveEvidence`, `ReplaceEvidence`) reload the contract once
via `GetConsistent` and re-apply the domain transition before surfacing an
error — a stale submit re-evaluates `hasStagedEvidence` on current state
(`EVIDENCE_REQUIRED`), a stale confirm sees `DUPLICATE_CONFIRMATION`, a
stale removal sees `EVIDENCE_MEDIA_INVALID`. Other `Save` callers surface
the conflict as an error rather than silently overwriting — the previously
documented "pre-existing pending-credit lost-update window" is closed for
every whole-contract writer, not only the reported pair.

Residual: the first write to a pre-change row (no `Revision` attribute)
still tolerates `attribute_not_exists`, so two writers racing the very
first post-deploy write on the same legacy row could both pass. The window
is one write per row and is documented, not silently claimed closed.

### Focused removal write (BUG-0081-05)

`RemoveEvidenceHandler` switches from `ContractWriter.Save` to a new
focused port `EvidenceRemovalWriter.SaveEvidenceRemoval(contract)`. The
DynamoDB adapter issues one `UpdateItem`:

```
SET PendingCredits = :credits, RetractedEvidence = :retracted,
    Revision = :newRevision
```

conditioned on `attribute_exists(PK) AND #state = :in_progress AND
<departedSetMatch> AND <disputeSetMatch> AND <revisionMatch>`. It writes
no other attribute, releases nothing, and never consults the season
adjudication fence — flag-only changes cannot alter merit or standing.
Post-commit blob deletion stays best-effort with the existing reporter.

### Replacement attach (BUG-0081-02)

Domain: `MissionContract.ReplaceEvidence(objectiveID, unitID string,
media MediaURI) (MeritCredit, error)` resolves the confirmation id exactly
like `confirm`, requires the pending credit to exist with `Removed ==
true`, requires `media != ""` and `!c.EvidenceRemoved(media)`, then sets
`MediaURI = media`, `Removed = false`, and returns the credit. It touches
neither `confirmedUnits` nor `currentPhase` nor limits. States other than
`IN_PROGRESS`, live-media credits, unknown units, and retracted target
URIs resolve `ErrEvidenceMediaInvalid` (or the existing state/terminal
errors).

Application: `ReplaceEvidenceHandler` mirrors `HandleWithMedia` —
`Get`, `canAdjudicate`, `NewMediaURI` contract-prefix validation,
`evidence.Exists`, then `contract.ReplaceEvidence`, then `writer.Save`
with the same once-reload retry on `ErrContractWriteConflict`. No season
lookup: the credit was already season-validated at confirmation, and the
credit-bearing save retains the existing season fence for merit-relevant
writes.

Interface: `POST /api/v1/missions/contracts/{contract_id}/evidence/replace`
with `{objective_id, unit_id, media_uri}` → `200` credit projection;
errors map through `PublicCode` (`EVIDENCE_MEDIA_INVALID`,
`CONTRACT_NOT_IN_PROGRESS`, `FORBIDDEN`, …). Registered in
`composition/server.go` behind `auth.Authenticate`.

Contract detail already exposes `removed` and `media_uri` on pending
credits (`REQ-MCF-022`), which the webapp consumer needs to offer the
replace flow — no projection change required.

### Per-object retraction marker (BUG-0081-04)

New item shape in the same table: `PK = "EVIDENCE_OBJECT"`,
`SK = <media_uri string>` (e.g. `evidence/{contract}/{object}`). Only the
unstaged branch of `RemoveEvidenceHandler` uses it, via a new port:

```go
type EvidenceRetractionMarker interface {
    MarkRetracted(uri domain.MediaURI) error
    WithdrawRetracted(uri domain.MediaURI) error
}
```

implemented by `ContractStore` (it owns the table). Unstaged protocol:

1. `MarkRetracted(uri)` — idempotent `PutItem`.
2. Consistent `Get` of the contract; if **any** pending credit (removed or
   not) references `uri`, `WithdrawRetracted(uri)` and return
   `ErrEvidenceMediaInvalid` (the staged path owns flagged media).
3. Otherwise `objects.Delete(uri)`; marker remains as a permanent
   tombstone.

Confirmation-side atomicity: `saveCreditBearing` already builds the
credit-staging transaction; it now appends one `ConditionCheck
attribute_not_exists(PK)` per distinct non-empty `MediaURI` across pending
credits, keyed by the same `EVIDENCE_OBJECT` partition. Any staging write
(confirm or replace) therefore conflicts atomically if a marker committed
first. Interleavings:

- Marker before staging tx → `ConditionalCheckFailed` → mapped to
  `ErrEvidenceMediaInvalid` (the object is gone anyway).
- Staging tx before marker → step-2 consistent re-read sees the credit →
  marker withdrawn, blob kept.
- Marker between staging-tx start and commit → DynamoDB evaluates the
  condition at commit; the staging tx fails. No live credit over a
  deleted object is possible.

`Save`'s non-credit-bearing paths cannot stage media and need no check.

### Bucket lifecycle (BUG-0081-06)

`template.yaml` `expire-evidence` rule gains:

```yaml
NoncurrentVersionExpiration:
  NoncurrentDays: 30
```

30 days bounds post-delete retention without impeding the 365-day current
-expiry semantics. The S3 integration test enables/checks versioning and
asserts `ListObjectVersions` shows no retained noncurrent version beyond
the delete marker after `Delete` (LocalStack honors the lifecycle
configuration where supported; where the emulator cannot age versions, the
test asserts the lifecycle rule is deployed/configured and version state
is inspected rather than only `HeadObject`).

## Public Contract

- New route `POST /api/v1/missions/contracts/{contract_id}/evidence/replace`
  (`200` credit projection; `422` codes reuse `PublicCode`).
- `Revision`, `RetractedEvidence`, and `EVIDENCE_OBJECT` items are internal
  persistence details — no response-shape or authorization changes beyond
  the new route.
- `ErrContractWriteConflict` is internal; handlers resolve it via reload or
  surface the existing public codes after re-evaluation.

## Rollback

Code rollback leaves `Revision`/`RetractedEvidence` attributes and
`EVIDENCE_OBJECT` markers inert — older builds ignore unknown attributes
and never read the marker partition. The lifecycle rule is additive.
Tombstoned objects remain deleted; no data migration is required or
performed.
