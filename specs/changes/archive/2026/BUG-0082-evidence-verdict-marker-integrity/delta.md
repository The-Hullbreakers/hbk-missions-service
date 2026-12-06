---
change_id: BUG-0082
artifact: canonical-delta
status: drafted
updated: 2026-12-06
---

# Canonical Delta — mission-contract-fulfillment

## MODIFIED

### REQ-MCF-016 — Read grant for stored evidence media

Retraction durability is strengthened: every adjudication path that drops
or rewrites a pending credit — full reject, per-unit verdict, and evidence
replacement — first records the credit's retracted `media_uri` in the
contract's durable retraction set when it is not already present. A media
reference that was ever flagged `removed` therefore stays ineligible for
read grants at every later lifecycle stage, including rows written before
the retraction set existed. All other grant properties — role gates,
ownership ordering, existence check, expiry — are unchanged.

#### SCN-MCF-RETRACT-VERDICT-DURABLE — Verdicts cannot reopen retracted media

Given a pending credit flagged `removed` whose URI is recorded only by the
flag (legacy row, no retraction-set entry), when a reviewer rejects the
contract or rejects that unit, or a member replaces the retracted media,
then the URI remains in the durable retraction set and every later read
grant attempt for it resolves `422 EVIDENCE_MEDIA_INVALID`.

### REQ-MCF-020 — Adjudicate a pending contract

Approval commits the adjudicated contract state, roster release,
reservation release, and materialized credits under the season and
revision fences. Approval attaches no new evidence, so the per-object
retraction-marker checks that guard evidence *staging* writes do not apply
to the approval transaction; the write stays within the DynamoDB
transaction action limit for adjudications up to ~96 staged credits
(season check + contract put + roster/reservation releases + credit puts).
Adjudicating more staged credits in one transaction remains a pre-existing
ceiling that requires a batching redesign — recorded as residual risk, not
introduced by this change. All other adjudication properties —
exactly-once credit identity, duplicate-verdict signals,
revision/departure/dispute fences — are unchanged.

#### SCN-MCF-APPROVAL-SCALE — Approval succeeds at documented partial-fulfillment scale

Given a pending solo contract with 49 staged credits carrying distinct
media references, when a reviewer approves, then the contract completes,
all staged credits materialize to the ledger, and the active-slot and
definition-reservation releases commit atomically.

### REQ-MCF-028 — Remove staged evidence media

The transactional retraction-marker check that guards credit-staging
writes evaluates only media referenced by *live* pending credits. A
`removed` credit's URI — including one left behind by an unstaged
deletion whose marker could not be withdrawn — never blocks a subsequent
confirmation, replacement, or submission while independent live evidence
satisfies the bar. A marker still blocks staging of the same URI while any
live credit references it. Marker tombstones themselves, the focused
removal write, and the unstaged-deletion protocol are unchanged.

#### SCN-MCF-MARKER-REMOVED-SKIP — Removed credits do not strand submissions

Given a contract whose removed credits share a URI with a stranded
retraction marker while another credit carries independent live media,
when the contract is submitted or a removed attachment is replaced, then
the write commits and the live evidence continues to satisfy the review
bar.

### REQ-MCF-010 — Commit adjudication and credits atomically

Transaction-cancellation classification inside the credit-bearing write
is region-separated: season-lock, write-range (contract put, roster and
reservation releases, credit puts), and retraction-marker failures each
map to their own signal. A cancellation spanning a write condition and a
marker check surfaces the write-range outcome — write conflict or
duplicate confirmation — never the evidence error. Exactly-once and
fencing guarantees are unchanged.

#### SCN-MCF-TX-ERROR-SEPARATION — Write failures keep their own signal

Given a credit-bearing write whose transaction is cancelled on both a
write condition and a retraction marker, when the error is classified,
then the caller observes the write-range failure (conflict or duplicate)
rather than `EVIDENCE_MEDIA_INVALID`.
