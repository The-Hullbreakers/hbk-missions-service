---
change_id: BUG-0066
status: archived
---

# Design

## Domain Model And Business Policy

Business capability: Seasonal Category Competition. Ubiquitous language:
fixed local preview, competition window, simulated break, and recurring series.
The Season is the policy owner for schedule transitions. Its invariant is
unchanged: a season without a schedule cannot freeze or generate a successor
through the scheduler. The new optional timestamp is display data. No domain events
are introduced. Counterexample: a normal recurring season still freezes
and rolls over using its series, even if it is unofficial.

```yaml
layer_scope:
  domain: affected
  application: not_affected
  boundary: affected
  infrastructure: affected
  interface: affected
  composition: not_affected
```

Interface scope is the existing season response shape only; no handler or
route changes. The existing scheduler applies its unchanged policy.

## Persistence

Persist `StartsAt` and `PreviewEndsAt` without series attributes. The
DynamoDB adapter projects the exact prior synthetic series as a preview
window on read, without writing to the table. Ordinary schedules keep the
same representation. A preview with no schedule is already ignored by
the scheduler; no lifecycle special case is needed.

The loopback-only loader compares an exact before/after season row and
conditionally updates calendar attributes. Fresh writes initially insert
a bare row, so a failed batch does not anchor a date. Successful earlier
batches may remain after a failed insert; retry is safe, not atomic.
