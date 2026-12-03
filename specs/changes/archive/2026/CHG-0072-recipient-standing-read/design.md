# CHG-0072 - Design and boundary

## Model and use case

Application RED opens `GetRecipientStandingHandler` with the existing
ports — `SeasonReader`, `OverallCreditsReader`, `LeaderboardReader` —
and no new outgoing port:

`Handle(seasonID, recipientID string) (RecipientStandingResult, error)`

1. `SeasonReader.Get` resolves the season; a miss propagates
   `domain.ErrSeasonNotFound`.
2. `OverallCreditsReader.ListOverallCredits` loads the season's
   INDIVIDUAL credit facts plus the completed-contract map, and
   `domain.ProjectOverallStandings` ranks them under the REQ-SCC-020
   ordering. The recipient's index in that projection is their
   overall rank; absence maps to `domain.ErrStandingNotFound`.
3. The recipient's categories are the distinct `Category` values of
   their own credits — only buckets where they can hold a rank. For
   each, `LeaderboardReader.ListStandings(seasonID, category,
   TrackIndividual, 0)` plus `domain.BuildLeaderboard` reproduces
   exactly the public category-leaderboard projection, and the
   recipient's entry is selected. This reuses the same read path as
   `leaderboards/{category}` and `/me`, so ranks cannot diverge
   between endpoints.

No new domain behavior is required: `ProjectOverallStandings`,
`BuildLeaderboard`, and `CompareStanding` already own the ranking
rules, so there is no Domain production file and no Domain RED —
recorded as a demanded-layer decision. No new infrastructure adapter
is required either: `SeasonStore`, `OverallCreditsStore`, and
`MeritLedgerStore` already satisfy all three ports, so there is no
Infrastructure production file; the real adapters are exercised by
the tagged composition-route boundary test.

`RecipientStandingResult` and `RecipientCategoryStanding` are
Application-layer result shapes, not domain concepts; entries reuse
`domain.LeaderboardEntry`. The caller identity is not an input — the
route is member-authenticated and returns the requested recipient's
public facts, like the existing leaderboards.

## Public REST contract

`GET /api/v1/missions/seasons/{season_id}/standings/recipients/{recipient_id}`
requires the existing authenticated session. Season ID is explicit
and bound to one season; `recipient_id` is the identity-service user
ID, treated as an opaque string. Responses:

- `200`: `{"season_id", "recipient_id", "track": "INDIVIDUAL",
  "overall": {rank, recipient_id, track, total, completed_missions,
  unique_objectives}, "categories": [{category, rank, recipient_id,
  track, total, completed_missions, unique_objectives}]}` —
  `categories` sorted by category name, listing only buckets where
  the recipient holds a standing.
- `404 SEASON_NOT_FOUND`: unknown season.
- `404 STANDING_NOT_FOUND`: the recipient has no INDIVIDUAL standing
  in the season.
- `401 UNAUTHORIZED`: missing or invalid session (existing
  middleware behavior).

Place the HTTP handler in
`internal/missions/interface/http/recipient_standing.go`, use-case
wiring and the route line in `internal/missions/composition/
server.go`, and a `MissionsRecipientStandingRoute` GET event in
`template.yaml`. The mux pattern shares only the literal
`standings/recipients` prefix — no conflict with `standings/overall`
or `standings/history`. Keep every existing route unchanged.

## Layer gates and scope

Application and Boundary are affected: Application RED
(TEST-0072-001) first, then Application GREEN/BLUE; Boundary RED
(TEST-0072-002 doubles-level, TEST-0072-003 real composition) after
the Application gate, then Boundary GREEN/BLUE. The portfolio
approval of 2026-12-03 stands in for the per-gate human approvals
and is recorded per gate in `verification.md`. Mapped production
files: `internal/missions/application/get_recipient_standing.go`,
`internal/missions/interface/http/recipient_standing.go`,
`internal/missions/composition/server.go` (additive wiring),
`template.yaml` (additive route). `template.yaml` is an existing
long provider configuration file — append one route resource, touch
nothing else. All new files stay below 150 physical lines.
Authentication and response privacy are covered by the boundary
scenarios; tests use owned fresh tables on the
`hbk-missions-dynamodb-test` container (`:18000`).
