---
change_id: BUG-0081
artifact: canonical-delta
status: active
updated: 2026-12-06
---

# Canonical Delta — mission-contract-fulfillment

## ADDED

### REQ-MCF-029 — Replace retracted evidence media

`POST /api/v1/missions/contracts/{contract_id}/evidence/replace` accepts
`{"objective_id", "unit_id", "media_uri"}` and attaches a freshly uploaded,
stored media reference to the existing staged credit for that unit whose
media was retracted (`removed: true`). The caller must satisfy the
`REQ-MCF-007` authority rule and the contract must be `IN_PROGRESS`
(`403 FORBIDDEN` / `422 CONTRACT_NOT_IN_PROGRESS` otherwise). The
`media_uri` must be a contract-owned object that exists in storage
(`422 EVIDENCE_MEDIA_INVALID` for foreign, unknown, missing, traversal, or
previously retracted references). On success the pending credit records the
new `media_uri` with `removed` cleared and the response is `200` with the
credit projection. The operation never creates a second credit, never
advances phase progression, and never consumes additional unit limit — the
unit was already confirmed. The retracted `media_uri` remains permanently
ineligible: it stays recorded as retracted and can never satisfy a read
grant or be re-staged. A unit with no retracted staged credit — unknown,
live-media, adjudicated, or never confirmed — resolves `422`
`EVIDENCE_MEDIA_INVALID`.

#### SCN-0081-REPLACE-ATTACH — Replacement media satisfies the evidence bar

Given an `IN_PROGRESS` contract whose only staged credit carries retracted
media, when a roster member uploads a corrected object and calls replace
with the same `objective_id`/`unit_id`, then the credit records the new
`media_uri`, `removed` clears, the contract still holds exactly one staged
credit for the unit, and `submit` succeeds.

#### SCN-0081-REPLACE-OLD-STAYS-RETRACTED — Old reference never revives

Given a credit whose media was replaced, when a reviewer or member requests
a read grant for the old `media_uri`, then it resolves `422`
`EVIDENCE_MEDIA_INVALID` (reviewer) or `403 FORBIDDEN` (member); confirming
the old `media_uri` again resolves `422 EVIDENCE_MEDIA_INVALID`.

#### SCN-0081-REPLACE-LIVE-REJECTED — Live media cannot be replaced

Given a staged credit with live (non-retracted) media, when replace is
called for that unit, then the response is `422 EVIDENCE_MEDIA_INVALID` and
the credit is unchanged.

## MODIFIED

### REQ-MCF-016 — Read grant for stored evidence media

A `media_uri` recorded `removed` on a pending credit — or recorded in the
contract's durable retraction set — is retracted media at every contract
lifecycle stage, including after adjudication drains pending credits: for
`admin`/`moderator` it resolves `422` `EVIDENCE_MEDIA_INVALID` before the
existence check, while the member path applies the ownership gate first —
a member sees the same `403 FORBIDDEN` whether the credit carrying the
reference is live or removed, so removal state never leaks across
recipients. Retraction survives approve, reject, and per-unit verdicts
because it is persisted independently of the pending-credit set.

#### SCN-0081-READ-AFTER-VERDICT — Verdict cannot reopen retracted media

Given a contract whose staged media was retracted and then approved,
rejected, or partially adjudicated, when a reviewer requests a `media-url`
grant for the retracted `media_uri`, then the response is `422`
`EVIDENCE_MEDIA_INVALID` even though the contract no longer holds pending
credits.

### REQ-MCF-019 — Submit a contract for review

Every whole-contract write — submit included — commits only while the
stored contract revision equals the revision the writer loaded. A write
computed on a stale snapshot (for example before a committed evidence
removal) conflicts atomically instead of restoring pre-removal flags; the
handler reloads the contract once and re-evaluates the domain transition —
including the staged-evidence bar — against current state before
surfacing an error. A stale submit can therefore never send review a
contract whose only proof was already retracted.

#### SCN-0081-SUBMIT-STALE — Racing submit cannot resurrect removed media

Given a teammate retracts the contract's only attached media while another
member's submit is in flight, when the stale submit write runs, then it
conflicts, the contract remains `IN_PROGRESS` with the retraction intact,
and a retried submit resolves `422 EVIDENCE_REQUIRED`.

### REQ-MCF-028 — Remove staged evidence media

Retraction is durable and fenced:

- Every retracted `media_uri` is additionally recorded in the contract's
  persisted retraction set, which survives adjudication and is never
  removed by replacement — the old object can never become readable or
  eligible again.
- Flag-only removal persists through a focused conditional update of the
  pending-credit attributes and retraction set only. It requires the
  stored contract to remain `IN_PROGRESS` with the same departed set,
  dispute set, and revision the caller loaded, and it is not subject to
  the season adjudication fence — retraction changes no merit or standing,
  so it remains available on in-progress contracts after season
  finalization.
- Removing an uploaded object that no pending credit references first
  writes a durable per-object retraction marker, then re-reads the
  contract consistently: if any credit now references the object the
  marker is withdrawn and the blob is kept; otherwise the blob is
  deleted. Every credit-staging write (confirmation and replacement)
  carries a transactional check that no retraction marker exists for the
  referenced media, so a confirmation racing unstaged deletion conflicts
  atomically instead of staging deleted evidence.
- Whole-contract writes that can overwrite pending credits require the
  stored contract revision to match the loaded snapshot's revision, so a
  stale write cannot erase committed retraction flags in either ordering.

#### SCN-0081-REMOVE-AFTER-FINALIZE — Retraction survives season close

Given a contract still `IN_PROGRESS` after its season finalized, when a
roster member retracts staged media that was never submitted, then the
removal commits `204`, the flag persists, and no merit or standing
changes.

#### SCN-0081-UNSTAGED-RACE — Racing confirm cannot orphan deleted media

Given an uploaded object no credit references and a confirmation attaching
that object in flight, when unstaged deletion runs, then exactly one side
commits: either the confirmation stages the media and the deletion
withdraws, or the deletion commits the marker and deletes the blob and the
confirmation conflicts — never a live credit over a deleted object.

### REQ-MCF-018 — Evidence store adapter verified against an emulator

The evidence bucket lifecycle bounds retention of deleted objects: besides
expiring current objects, it expires noncurrent versions within a bounded
window so a successful `Delete` cannot leave bytes accumulating behind a
delete marker indefinitely. The adapter contract verifies version-aware
deletion — after `Delete`, no current or noncurrent version older than the
configured bound remains readable as stored evidence.

#### SCN-0081-S3-NONCURRENT — Deleted uploads expire noncurrent versions

Given versioning enabled on the evidence bucket, when an object is
deleted, then the bucket lifecycle configuration carries a bounded
noncurrent-version expiration and the storage test observes version state,
not only the delete-marker-hidden current view.

## REMOVED

None.
