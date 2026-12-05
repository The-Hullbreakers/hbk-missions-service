---
change_id: BUG-0077
artifact: rollout
status: implemented
updated: 2026-12-05
---

# Rollout — BUG-0077

## Deployment Shape

Standard Lambda deployment through the existing pipeline. No schema migration,
new table, IAM change, environment variable, dependency, or infrastructure
resource is required.

## Data Compatibility

- Existing contracts and embedded disputes continue to load unchanged.
- Dispute guard items are additive write-only uniqueness tombstones. Disputes
  created before deployment have no guards; the domain/application rejection
  still protects fresh reads, but stale pre-deployment duplicates cannot be
  retroactively guarded without a separately approved reconciliation.
- Submission active-slot release applies to future submit writes. Contracts
  already pending before deployment may still occupy slots until they reach a
  terminal state; no automatic data mutation is included.

## Rollback

Rollback is code-only. Do not delete dispute guard items automatically: they
are inert to readers and preserve uniqueness evidence if the fix is redeployed.
Any data reconciliation requires separate approval.

## Operational Verification After Deploy

1. Submit a media-backed contract in a controlled environment and verify the
   roster active-slot count decreases while same-definition retake remains
   blocked.
2. Exercise approve/reject once and verify normal behavior remains unchanged.
3. Raise, resolve, and re-raise a dispute; verify `422
   DISPUTE_ALREADY_EXISTS` and preserved resolution.
4. Inspect review queue behavior with existing pending contracts.
