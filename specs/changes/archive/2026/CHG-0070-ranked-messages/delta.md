# CHG-0070 - Ranked messages behavioral delta

## US-0070-001 - See my season result

### REQ-0070-001 - Publish the latest official season recap

ADDED (canonical target REQ-SCC-020 / REQ-SCC-004): when an `Official`
season finalizes through the guarded adjudication commit, the service
stages the REQ-SCC-020 overall INDIVIDUAL projection for the locked
attempt and, inside the same constant-size transaction, writes a
by-season ready marker plus a newest-order index row ordered by
adjudication cutoff (fixed-width UTC nanoseconds, season/attempt
tie-break). The GET ranked-messages query reads only the newest
committed recap marker — query limit one, strongly consistent — and
never consults live standings. A caller sees a `season_recap` message
only when the latest published recap contains their own placement;
unranked, acknowledged, empty, unpublished, practice, or
legacy-unmaterialized recaps produce no message and never fall back to
an older recap. No per-player rows are written inside the commit
transaction; staged rows that never committed are never exposed.

#### SCN-0070-001 - Fresh member sees only the intro

Given no published recap exists and the member never acknowledged the
intro, when the member lists ranked messages, then the response is
`200` with exactly the `ranked-intro.v1` intro entry and
`Cache-Control: private, no-store`.

#### SCN-0070-002 - Ranked member sees recap then intro

Given the latest published official recap ranks the member third with
120 merits among 48 participants, when the member lists ranked
messages before acknowledging, then the response contains
`season-recap:<season-id>` with `kind: season_recap`, `season_id`,
`rank: 3`, `merits: 120`, `participants: 48` first, then
`ranked-intro.v1` with `kind: intro`.

#### SCN-0070-003 - Latest recap suppresses older results

Given an older published recap ranks the member but the newest
published recap does not, when the member lists ranked messages, then
no `season_recap` entry appears — there is no fallback to the older
recap.

#### SCN-0070-004 - Practice and legacy seasons stay silent

Given a finalized unofficial season and a finalized official season
created before this change (no recap marker), when any member lists
ranked messages, then neither produces a `season_recap` entry.

### REQ-0070-002 - Acknowledge a ranked message for the caller only

ADDED (canonical target REQ-SCC-021): the authenticated caller's
identity — and only that identity — selects which receipts are read
and written. `PUT .../acknowledgement` returns `204` for the intro or
for a `season-recap:<season-id>` whose published recap holds the
caller's own placement, including older published recaps and repeated
acknowledgements. Unknown IDs, malformed IDs, recaps that were never
published, and recaps where the caller holds no placement return
`404`. Receipts are bound to player + message ID, written with a
conditional put where `ConditionalCheckFailed` means success, carry
no TTL, and are read strongly consistently. No write occurs for an
ineligible message.

#### SCN-0070-005 - Acknowledge removes the pending message

Given the member has a pending recap and intro, when the member
acknowledges `season-recap:<season-id>` then lists messages again,
then the recap entry is gone while the intro remains until it too is
acknowledged; a repeat acknowledgement still returns `204`.

#### SCN-0070-006 - Acknowledge an older recap after a successor

Given a newer recap has been published while the member's client still
displays the older one, when the member acknowledges the older
`season-recap:<season-id>`, then it returns `204` because that
published recap still holds the member's placement.

#### SCN-0070-007 - Reject unknown and foreign acknowledgements

Given a message ID that is malformed, unknown, never published, or a
recap where the caller holds no placement, when the member
acknowledges it, then the response is `404` and no receipt is written.
Another player's acknowledgement never affects the caller's list.

#### SCN-0070-008 - Missing session fails closed

Given no authenticated session, when either endpoint is called, then
the response is the existing `401` authentication behavior and no
ranked data or receipt is produced.
