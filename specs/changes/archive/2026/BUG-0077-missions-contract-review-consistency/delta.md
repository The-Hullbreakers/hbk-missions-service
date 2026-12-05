---
change_id: BUG-0077
artifact: canonical-delta
status: implemented
updated: 2026-12-05
---

# Canonical Delta — mission-contract-fulfillment

## ADDED

None — the change restores and tightens behavior the capability already owns.

## MODIFIED

### REQ-MCF-019 — Submit a contract for review

The transition to `PENDING_VALIDATION` and the release of every roster member's
active-contract slot are one atomic write. A successful submit therefore makes
capacity available for a different mission definition immediately, while the
per-player+definition reservation remains held and continues to block retaking
the submitted definition. If the contract write cannot commit, no active-slot
entry is released.

#### SCN-MCF-SUBMIT-SLOT-RELEASED — Submission frees capacity, not the definition

Given `player-1` is at the active-contract limit with an `IN_PROGRESS` contract
for definition X, when they submit it for review, then they may accept a
contract for different definition Y but acceptance of definition X is still
rejected with `MISSION_DEFINITION_ALREADY_ACTIVE`. A stale pre-submit write
cannot regress the stored contract from `PENDING_VALIDATION` to `IN_PROGRESS`,
and neither stale non-terminal nor stale terminal aggregate writes can overwrite
a committed terminal verdict.

### REQ-MCF-020 — Adjudicate a pending contract

Approval and rejection are exclusive verdicts. Each write requires the stored
contract to still be `PENDING_VALIDATION` in addition to the existing
departed-set and season fences. A verdict computed on a stale snapshot is
rejected as `CONTRACT_NOT_PENDING_VALIDATION` when the stored row is no longer
pending; the losing write persists no contract transition, releases no slots or
reservations, and writes no credits. The first committed verdict remains the
coherent truth.

#### SCN-MCF-VERDICT-REJECT-AFTER-APPROVE — Rejection cannot erase awarded completion

Given one reviewer commits approval for a pending contract while another holds
a pre-approval rejection snapshot, when the stale rejection write runs, then it
conflicts, the contract stays `COMPLETED`, and the approved credits remain the
only ledger effect.

#### SCN-MCF-VERDICT-APPROVE-AFTER-REJECT — Approval cannot revive a rejection

Given one reviewer commits rejection while another holds a pre-rejection
approval snapshot, when the stale approval write runs, then it conflicts, the
contract stays `DISQUALIFIED`, and no credits are written.

### REQ-MCF-021 — List the pending review queue

The reviewer queue is complete: storage reads follow every result page until no
`LastEvaluatedKey` remains before filtering contracts to `PENDING_VALIDATION`.
A pending contract on a later page is returned exactly like one on the first
page.

#### SCN-MCF-QUEUE-PAGED — Later-page pending work is visible

Given closed contract rows fill the first storage page and a newly submitted
contract sorts onto a later page, when a moderator requests the review queue,
then the response includes the submitted contract.

### REQ-MCF-024 — Dispute an adjudication outcome

A dispute identity is unique for the triple `(contract, objective, member)`.
Creating a second dispute for that triple is rejected with `422`
`DISPUTE_ALREADY_EXISTS`, whether the existing dispute is open or resolved.
Resolution remains immutable: create cannot reopen a resolved dispute, replace
its reason, or remove `resolved_by`. Creation appends only its own entry and
resolution updates only that entry, so stale dispute writes cannot restore an
older contract verdict or overwrite unrelated dispute entries. Uniqueness is
enforced atomically at persistence time so a stale create cannot overwrite a
committed resolution. Every whole-aggregate contract write additionally
requires the stored dispute set to equal exactly the snapshot's dispute set,
so a write computed before any dispute mutation conflicts rather than erasing
the committed dispute or resolution — including rows written before focused
dispute writes existed.

#### SCN-MCF-DISPUTE-DUPLICATE — Duplicate dispute is rejected

Given `player-1` already raised a dispute for objective `obj-a`, when they
submit another dispute for the same objective, then the response is `422`
`DISPUTE_ALREADY_EXISTS` and the original dispute is unchanged.

#### SCN-MCF-DISPUTE-RESOLUTION-IMMUTABLE — Create cannot erase resolution

Given a moderator resolved `player-1`'s dispute for `obj-a`, when `player-1`
submits another dispute for `obj-a`, then the response is `422`
`DISPUTE_ALREADY_EXISTS`, the stored dispute remains `RESOLVED`, and the
moderator attribution is preserved.

## REMOVED

None.
