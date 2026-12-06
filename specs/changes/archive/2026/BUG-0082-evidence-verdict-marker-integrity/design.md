---
change_id: BUG-0082
artifact: design
status: drafted
updated: 2026-12-06
---

# Design — BUG-0082 evidence verdict/marker integrity

## Root causes

1. **Lost retraction record.** `MissionContract.retracted` is the durable
   set, but credits flagged `removed` before the set existed carry their
   only record on the pending credit itself. `applyVerdict`, `Reject()`,
   and `ReplaceEvidence` remove or rewrite that carrier without first
   migrating the URI into `retracted`.
2. **Marker checks on a non-attaching write.** `saveCreditBearing` always
   appends one `ConditionCheck` per distinct pending-credit URI. Approval
   materializes already-staged credits — it never attaches media — so the
   checks only consume transaction slots and overflow the 100-action limit
   at 49 distinct uploads.
3. **Removed credits checked as live.** `retractionMarkerChecks` iterates
   every pending credit, including `Removed` ones whose URIs are already
   retracted; a stranded tombstone on such a URI then fails unrelated
   staging writes forever.
4. **Error classification order.** `saveCreditBearing` returns
   `ErrEvidenceMediaInvalid` for any marker-range `ConditionalCheckFailed`
   before callers can inspect write-range failures, so a combined
   cancellation loses the conflict/duplicate signal.

## Changes

### Domain (`internal/missions/domain`)

- Add `(*MissionContract).retract(uri MediaURI)` helper that lazily
  initializes `c.retracted` and records the URI; `RemoveEvidence` reuses it.
- `applyVerdict`: before deleting each rejected pending credit, retract its
  `MediaURI` when `credit.Removed`.
- `Reject()`: before clearing `pendingCredits`, retract every removed
  credit's `MediaURI`.
- `ReplaceEvidence`: retract the credit's current (retracted) `MediaURI`
  before overwriting it with the replacement — preserves the record for
  legacy rows whose URI never entered the set.

### Infrastructure (`internal/missions/infrastructure/dynamodb`)

- `retractionMarkerChecks`: skip `credit.Removed` entries; document that
  only live media is guarded.
- `saveCreditBearing` gains a marker toggle (or a sibling entry point) so
  `SaveApproved` runs the season fence plus writes with no marker checks;
  `commitCreditBearing` (Save path: confirm/replace/submit) keeps them.
- Cancellation classification becomes region-separated inside
  `saveCreditBearing`: season check first (existing fence lookup), then
  any `ConditionalCheckFailed` in the write range `[1, 1+len(writes))`
  returns the wrapped transaction error so callers map contract-put
  conflicts and duplicate credits from the original positions, then
  marker-range failures return `ErrEvidenceMediaInvalid`. A new
  `conditionalCheckFailedInRange` helper in `contract_store_condition.go`
  backs the scan; `retractionMarkerCheckFailed` is expressed through it.

## Tests

- Domain unit (`tests/unit/missions/domain/`): reject/verdict/replace on a
  legacy removed credit (flag only, empty retraction set) keeps
  `EvidenceRemoved(uri)` true.
- DynamoDB integration (`tests/integration/infrastructure/dynamodb/`):
  - approval of a pending solo contract with 49 distinct media credits
    commits (action count stays under the limit);
  - stranded `EVIDENCE_OBJECT` marker on a removed credit's URI does not
    block `Save` of a submit carrying independent live evidence;
  - combined write+marker cancellation surfaces the write-range error.
- Existing `RetractionMarkerBlocksStagingSave` keeps passing: live-credit
  URIs remain guarded.

## Risks and residual

- Legacy rows flagged `removed` without a retraction-set entry are healed
  lazily at the next verdict/replacement; rows adjudicated before this
  deploy and never touched again could still lose the record — bounded by
  the same window BUG-0081 accepted for revision-less rows. Mitigation:
  `EvidenceRemoved` already scans pending credits, and terminal contracts
  retain `PendingCredits` on the item, so the record survives until a
  verdict actually drops it — which is exactly the path this change
  fences.
- Skipping marker checks on approval means a marker stranded on a *live*
  credit's URI no longer blocks approval; the credit was already validated
  at staging time and the blob state is unchanged by adjudication.
- Approval still writes every credit in one transaction: ~96 staged
  credits is the hard ceiling (season check + put + releases + N credit
  puts vs DynamoDB's 100 actions). Beyond that needs a batching redesign —
  pre-existing, recorded as residual; the staging path has the same
  ceiling via marker checks.
