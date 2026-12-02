---
change_id: CHG-0070-ranked-messages
change_title: Publish season recaps as ranked messages
status: archived
validation_status: passed
final_human_approval: approved
risk: L3
context_scope: none
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
change_path: specs/changes/archive/2026/CHG-0070-ranked-messages/
archive_path: specs/changes/archive/2026/CHG-0070-ranked-messages/
verified_at: 2026-12-02
source_revision: e4e435d3febc5af7553d120c71cd3bb4f135ceb2
reviewer: user
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-GO_REST_API_WORKFLOW
execution: sequential
max_parallel_agents: 1
---

# CHG-0070 - Publish season recaps as ranked messages

## Story and decision

US-0070-001 - See my season result: as an authenticated competitor, I
want the service to tell me when my finalized season ranking is
published and let me acknowledge it, so I notice my result without
polling leaderboards.

Gate 1 approved for the three-repo ranked-messages plan; the Missions
producer slice is approved to implement on
`feature/chg-0070-ranked-messages`. This dossier records the active
delta before RED. Two authenticated endpoints are added:

- `GET /api/v1/missions/ranked-messages` returns the caller's pending
  ranked messages: at most one `season_recap` entry for the latest
  published official recap in which the caller holds a placement,
  followed by the constant `ranked-intro.v1` intro while unacknowledged.
  Response is `200 {"messages":[...]}`; `messages` is `[]`, never null;
  `Cache-Control: private, no-store`.
- `PUT /api/v1/missions/ranked-messages/{message_id}/acknowledgement`
  acknowledges an eligible message for the authenticated caller only:
  `204` on first or repeat acknowledgement, `404` for unknown or
  non-eligible IDs, existing authentication behavior when unauthed.

The recap is produced inside the existing finalization pipeline: after
placement facts are staged and verified and before the guarded commit,
an official season with recap wiring reads the same overall credit
projection used by REQ-SCC-020 (`OverallCreditsReader` +
`domain.ProjectOverallStandings`), stages immutable per-player recap
rows under the locked attempt, and commits the existing constant-size
transaction extended by one by-season ready marker and one
newest-order index row. Unofficial seasons keep the existing commit
path and never produce a recap. Older finalized seasons are not
backfilled; staged-but-uncommitted rows stay invisible because only
the committed marker publishes a recap.

"Latest" means the newest published recap by adjudication cutoff —
fixed-width UTC nanoseconds with season/attempt tie-break — never
lexicographic season IDs and never live standings. If the latest recap
is unranked for the caller, already acknowledged, or empty, no older
recap is shown instead.

## Scope and risk

L3: two new authenticated public routes, a new persisted read model
(recap rows, ready marker, order index, acknowledgement receipts), and
a change to the finalization commit transaction can silently show
plausible incorrect rankings or leak another player's placement.
Identity comes only from `domain.CallerIdentity` at the HTTP boundary;
no player is ever taken from the request. No existing public API
changes; no SNS coupling; no migrations or backfills.

Tests use owned local resources (per-test DynamoDB tables on the local
endpoint), not persistent preview tables or production data.

## Consumer inventory and removal rule

No existing consumer calls the new routes; the web client consumes
them in a separate approved delta. Existing category leaderboard,
overall standings, statistics, and history routes are unchanged and
must keep working. Before cleanup, re-audit in-repo clients, templates,
tests, docs, and known external consumers; removal requires an
explicitly approved REMOVED delta.

## Outcome

```yaml
status: archived
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
archive_path: specs/changes/archive/2026/CHG-0070-ranked-messages/
verified_at: 2026-12-02
source_revision: e4e435d3febc5af7553d120c71cd3bb4f135ceb2
validation_status: passed
reviewer: user
context_scope: none
context_reason: canonical behavior and archived evidence are sufficient; no durable cross-session AI context needed
residual_risk: mutation testing unavailable in this repository; rollout smoke still recommended for the deployed API Gateway acknowledgement path
```
