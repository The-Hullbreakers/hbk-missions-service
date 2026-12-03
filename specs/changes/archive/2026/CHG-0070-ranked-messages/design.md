# CHG-0070 - Design and boundary

## Read model

Two focused Application ports in `internal/missions/application/
ranked_messages*.go` keep the use case provider-neutral:

- `RankedMessageReader` — `LatestRecapSeason(ctx) (string, error)`
  returns the newest published recap season ID or `""`;
  `PublishedRecapPlacement(ctx, seasonID, playerID)` resolves the
  by-season ready marker to its exact attempt and point-reads the
  caller's staged placement row, returning `*SeasonRecapPlacement`
  or nil; `Acknowledged(ctx, playerID, messageID)` point-reads the
  receipt.
- `RankedMessageWriter` — `Acknowledge(ctx, playerID, messageID)`
  conditionally puts the receipt; `ConditionalCheckFailed` is success.

`GetRankedMessagesHandler.Handle(ctx, identity)` and
`AcknowledgeRankedMessageHandler.Handle(ctx, identity, messageID)` take
`domain.CallerIdentity` only. The GET composes at most one recap entry
(latest published recap + own unacked placement) then the unacked
intro; it returns an empty non-nil slice when nothing is pending. The
ACK validates `ranked-intro.v1` or `season-recap:<season-id>` against
the published recap and the caller's own placement; ineligible IDs
return `domain.ErrRankedMessageNotFound` (HTTP `404`). Storage errors
propagate — they are never swallowed into empty results.

## Recap publication during finalization

`SeasonFinalizer` gains an optional recap pipeline through a
backward-compatible `WithSeasonRecap(credits, stager, committer)`
option; `NewSeasonFinalizer` keeps its seven-argument signature so
existing callers and tests are unchanged. After placement facts are
staged and verified and before commit, only when `season.Official` and
all recap deps are wired:

1. `OverallCreditsReader.ListOverallCredits(seasonID)` — the same
   strongly consistent credit/contract reads as REQ-SCC-020.
2. `domain.ProjectOverallStandings(credits, completed, seasonID)` —
   the existing production ranking, unchanged.
3. `SeasonRecapStager.StageRecap(attempt, standings)` — immutable
   per-player rows `PK=RECAP#<season>`,
   `SK=<attempt>#<cutoffKey>#<player>` with conditional puts; on
   conflict the stored row is re-read and must be identical, otherwise
   staging refuses and commit never runs. The cutoff key namespaces
   rows to the exact attempt cutoff: the attempt ID is deterministic
   per season, so a force-recovered lock that re-mints a new cutoff
   stages under fresh keys instead of conflicting forever.
4. `SeasonRecapCommitter.CommitWithRecap(season, attempt, facts)` —
   the existing guarded transaction plus two constant-size items: a
   by-season ready marker `PK=SEASON_RECAP, SK=<season>` carrying
   `AttemptID`/`Cutoff`, and a newest-order index row
   `PK=RECAP_ORDER, SK=<fixedwidth-nanos>#<season>#<attempt>`.

Unofficial seasons and unwired finalizers keep `Commit` exactly as
today. `Commit` and `CommitWithRecap` share one private transaction
builder; no per-player rows enter the transaction, so commit size
stays constant regardless of participant count. The order row's
fixed-width UTC-nanosecond cutoff plus season/attempt gives a total,
deterministic newest-first ordering; the GET queries that partition
with `ScanIndexForward=false, Limit=1, ConsistentRead`.

Because only the committed marker/order rows publish a recap, a
pre-commit crash leaves staged rows invisible; a reconcile resumes the
same attempt and re-stages idempotently. A rollback to a backend
without recap wiring commits without markers, so unfinished snapshots
are never exposed.

## DynamoDB layout (existing table, existing key style)

| Item | PK | SK | Notes |
| --- | --- | --- | --- |
| Recap placement (staged) | `RECAP#<season>` | `<attemptID>#<cutoffKey>#<playerID>` | Rank, Merits, Participants, SeasonID, AttemptID, Cutoff |
| By-season ready marker | `SEASON_RECAP` | `<seasonID>` | AttemptID, Cutoff, Status=READY; written in commit tx |
| Newest-order index | `RECAP_ORDER` | `<19-digit nanos>#<season>#<attempt>` | SeasonID, AttemptID, Cutoff; one per published recap |
| Acknowledgement receipt | `RANKED_ACK#<playerID>` | `<messageID>` | PlayerID, MessageID, AcknowledgedAt; no TTL |

All player-facing reads are point reads or the single limit-1 order
query — no scans. Receipt partition is per player, isolating
acknowledgements.

## HTTP and composition

`internal/missions/interface/http/ranked_messages.go` exposes two
handlers following the existing `CallerIdentityFromContext` +
`PublicCode` pattern. GET emits `{"messages":[...]}` with flat message
objects (`id`, `kind`, and for recaps `season_id`, `rank`, `merits`,
`participants`) and `Cache-Control: private, no-store`. PUT returns
bare `204`. Routes register in `composition/server.go` behind
`auth.Authenticate`; `template.yaml` gains the two RouteKeys. The
`RankedMessageStore` adapter implements both app ports; the same
instance serves GET and ACK wiring.

## Layer gates and scope

Application RED first (handlers + finalizer recap ports), then the
demanded minimal Domain sentinel, then Application GREEN/BLUE.
Boundary RED (HTTP contract) precedes Infrastructure GREEN for the
DynamoDB adapters and Interface/Composition wiring. Infrastructure
tests run against owned per-test tables on the local DynamoDB
endpoint. No eval/scoring configuration is authored; production
ranking code is reused unchanged. Files stay under 150 physical lines
except `template.yaml`, which keeps its documented size exception.

## Shared-path tightening: approval adjudication fence

`ContractStore.SaveApproved` previously committed a zero-credit
approval without the season adjudication fence. Because a zero-credit
verdict can still complete the contract — and completed-contract count
is a `ProjectOverallStandings` tie-break input that the recap
re-publishes — approval now always routes through
`saveCreditBearing`, which carries the `AdjudicationLock` fence. A
zero-credit approval during an active finalize fails with
`ErrSeasonAdjudicating` instead of committing an unfenced write; the
transaction's duplicate-index arithmetic (`creditStart+1`,
`len(items)+1`) accounts for the appended fence item. This is a
deliberate behavioral tightening on a pre-existing path, covered by
`TEST-INF-0070-FENCE-ZERO-CREDIT`; final review should confirm it is
in scope.

Recap correctness additionally depends on every credit write passing
through the adjudication fence (`attribute_not_exists(AdjudicationLock)`
in `seasonUnlockedCheck`). Any future or legacy unfenced
`MeritLedgerStore.Save` path would let the recap projection diverge
from the adjudicated facts; new credit writers must keep the fence.
