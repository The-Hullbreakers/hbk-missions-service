# CHG-0072 - Recipient standing behavioral delta

## US-0072-001 - Look up a competitor's season position

### REQ-0072-001 - Read one recipient's season standing

ADDED (canonical target REQ-SCC-022):
`GET /api/v1/missions/seasons/{season_id}/standings/recipients/{recipient_id}`
returns `200` with that recipient's INDIVIDUAL standing in the given
season: `season_id`, `recipient_id`, `track`, `overall` — the rank,
merit total and public tie-break facts under the REQ-SCC-020 ordering
— and `categories`, one ranked entry per category bucket where the
recipient holds an INDIVIDUAL standing, using the same public
leaderboard projection as `leaderboards/{category}` (rank, total,
completed_missions, unique_objectives), ordered deterministically by
category. `recipient_id` is the identity-service user ID. A member
without credited INDIVIDUAL merits in the season has no standing —
the route returns `404` `STANDING_NOT_FOUND`, not a rank of zero.
A missing season returns `404` `SEASON_NOT_FOUND`; a missing session
fails closed with the existing `401` authentication behavior.
Standings are recomputed from the ledger for any season state; the
response never exposes evidence, contract identifiers, unit
identifiers, other recipients, or private metadata — only the named
recipient's public ranking facts.

#### SCN-0072-001 - Read a recipient across categories

Given Kai has 190 merits in PVP_AIR and Mira leads the season with
200 across two categories, when a member requests
`standings/recipients/kai`, then it returns `200` with
`overall.rank` 2, `overall.total` 190, and `categories` containing
`{category: "PVP_AIR", rank: 1, total: 190}`.

#### SCN-0072-002 - Absent recipient has no standing

Given `player-9` has no INDIVIDUAL credits in `season-1`, when a
member requests `standings/recipients/player-9`, then it returns
`404` `STANDING_NOT_FOUND`.

#### SCN-0072-003 - Unknown season is not found

Given `season-x` does not exist, when a member requests
`standings/recipients/player-1`, then it returns `404`
`SEASON_NOT_FOUND`.

#### SCN-0072-004 - Missing session fails closed

Given no authenticated session, when the route is requested, then it
returns the existing `401` authentication behavior and no standing
data is produced.

#### SCN-0072-005 - Only the named recipient's public facts

Given a season with several ranked competitors, when a member
requests `standings/recipients/kai`, then the response contains only
Kai's overall and per-category public ranking facts — no other
recipient's row, no contract, evidence, or unit identifiers.

## Compatibility

ADDED: one new read-only endpoint. MODIFIED: no existing API
behavior — the paginated overall standings, per-category leaderboard,
`/me`, statistics, and history readers keep their contracts.
REMOVED: nothing.
