---
change_id: BUG-0077
artifact: design
status: implemented
updated: 2026-12-05
---

# Design — BUG-0077

## Root Causes

- **Verdict race:** `SaveApproved` fences existence and departed set only;
  rejection uses generic `Save`, which also lacks a review-state fence. Both
  verdicts can therefore commit against snapshots that were pending when read.
- **Submit slot leak:** the active-set release transaction builders run only
  for terminal states. `PENDING_VALIDATION` is non-terminal but canonically
  inactive, so submit leaves `PLAYER_ACTIVE` entries behind.
- **Pagination:** `listAll` performs exactly one Query page and discards
  `LastEvaluatedKey`.
- **Dispute overwrite:** the domain aggregate replaces the deterministic
  dispute map key without checking existence, and the embedded list cannot by
  itself express a DynamoDB uniqueness condition for one logical dispute key.

## Decisions

### Focused rejection write

`RejectContractHandler` will use a focused outgoing port:

```go
type RejectionWriter interface {
    SaveRejected(contract *domain.MissionContract) error
}
```

The DynamoDB adapter implements that single use-case operation. The contract
put requires an existing row, stored state `PENDING_VALIDATION`, and the same
departed set the reviewer adjudicated. It preserves the existing terminal
cleanup semantics (active-set and active-member reservation release) and writes
no credits. Cancellation of the contract put maps to
`ErrContractNotPendingValidation`; other transaction failures remain errors.

### Approval pending fence

`SaveApproved` appends `#state = :pending_validation` to its existing contract
put condition. Because `saveCreditBearing` prepends the season guard, the
contract cancellation index remains deterministic inside the actual
transaction; a contract-write conditional failure maps to
`ErrContractNotPendingValidation`, while credit-item failures continue to map
to `ErrDuplicateConfirmation` by index.

### Submission active-slot release

The non-terminal save path treats `PENDING_VALIDATION` as capacity-inactive:
the same conditional contract write transaction includes `rosterReleaseTx` for
the roster. A non-terminal aggregate write is also accepted only for a new row or a stored
`ACCEPTED`/`IN_PROGRESS` row; a generic terminal write is accepted only for a
new row or a stored non-terminal row. These fences prevent stale snapshots from
regressing pending review or erasing committed terminal verdict state while
slots and ledger effects remain released or written. Definition reservations are **not** released; they must survive
until terminal state or member departure under CHG-0053. Other non-terminal
states keep their current behavior.

### Pagination

`listAll` uses the DynamoDB query paginator (or equivalent
`ExclusiveStartKey` loop) until `LastEvaluatedKey` is empty. This shared read
fix also makes other list use cases complete, without changing their filtering
or ordering semantics.

### Atomic dispute uniqueness

`RaiseDispute` rejects an existing deterministic dispute key in the aggregate
with the new domain error `ErrDisputeAlreadyExists`. The HTTP mapper exposes it
as `422 DISPUTE_ALREADY_EXISTS`.

Persistence closes the stale race with a dedicated guard item in the same
transaction as an append-only dispute update:

- key partition `DISPUTE_GUARD`, sort key the deterministic dispute id;
- conditional put `attribute_not_exists(PK) AND attribute_not_exists(SK)`;
- no public projection and no read dependency.

`RaiseDisputeHandler` uses a focused `NewDisputeWriter` port
(`SaveNewDispute(contract, disputeID)`). The first successful create appends
only the new dispute list element and writes the guard atomically. Because the
write does not rewrite the contract aggregate, a snapshot taken before a
verdict, departure, or another dispute resolution cannot restore that older
aggregate state. The embedded-entry condition and guard both reject duplicates;
the guard intentionally remains after resolution as a uniqueness tombstone.

`ResolveDisputeHandler` uses a focused `DisputeResolutionWriter` port. The
adapter reads the current stored list consistently to locate the stable append
index, then one conditional DynamoDB `UpdateItem` requires the targeted entry
to still have the expected id and `OPEN` state while setting only `State` and
`ResolvedBy`. Resolution therefore cannot overwrite a concurrent verdict or an
unrelated dispute. Every whole-aggregate contract put additionally requires
the stored `Disputes` list to equal exactly the candidate snapshot's dispute
set (order-independent size plus per-entry match), so a verdict, departure,
submit, confirmation, or other aggregate write computed before a dispute
mutation conflicts instead of erasing committed dispute truth. Because the
fence compares the dispute entries themselves, rows written before focused
dispute writes existed receive the same protection without a revision marker
or migration. This is targeted write isolation for dispute mutations, not
general aggregate versioning.

## Public Contract

One new stable error code: `DISPUTE_ALREADY_EXISTS` (`422`). No response shape,
route, authorization role, identity source, IAM permission, dependency, or
secret changes.

## Rollback

Rolling back code leaves guard items inert. Because guards are never read,
rollback does not weaken existing rows; it only removes the new atomic create
protection. No automatic data deletion is part of rollback.
