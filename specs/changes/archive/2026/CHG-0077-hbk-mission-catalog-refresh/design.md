# Design — CHG-0077

## Catalog ownership

`seeds/` remains the canonical catalog location. The 18 `hbk-*-missions.json` files
stay small enough for one DynamoDB transaction each; their English snapshots live in
`seeds/translations/`. `intro-missions.json` remains manually owned and is appended
to the default collection. The temporary authoring package and manifest are not product
operator files and are not copied as extra canonical artifacts.

## Shared loader

A small `scripts/hbk_catalog.py` module owns the ordered catalog list, environment
filtering, translation loading, cross-file duplicate rejection, and the 33-mission
per-file transaction guard. It returns `(filename, selected_rows)` groups so the seed
entry point can prevalidate all groups before any write.

`seed_missions.py` preserves its CLI. With explicit `--catalog`, it keeps the existing
single-catalog behavior. Without `--catalog`, it uses the shared default collection:
all 18 HBK catalogs plus First Blood for staging/local use; only First Blood is eligible
for production. Apply mode first runs a read-only synchronization plan for every group,
then applies the already validated transaction actions group by group. Reusing the
planned actions avoids a second full read of the 204-mission collection; the row/season
conditions inside each transaction remain fail-closed if concurrent state changes. If
the planned active season identity differs between catalogs, the collection fails before
the first write. A mid-sequence failure is reported with partial application possible;
rerun is safe because synchronization is idempotent.

## Prune command

`scripts/prune_mission_catalog.py` loads and validates the same default collection,
queries only the DEFINITION and OFFER partitions, and classifies rows by `DefinitionCode`.
Only the exact 48 codes published by the retired racing/PvP/competitive/team seed files
are deletion-eligible; current collection codes win first, and foreign, future, or
unparseable codes are reported as skipped rather than deleted. Dry-run is the default.
`--apply` deletes in
transactions of at most 100 conditioned `Delete` actions. Remote non-loopback targets
require `--confirm-remote`. The command never scans or writes CONTRACT, SEASON, merit,
identity, or user partitions.

## Deployment compatibility

The existing CI deploy command already invokes `scripts/seed_missions.py --environment <env>`.
Keeping that entry point and making its default catalog environment-aware avoids broken
references to deleted legacy racing content without editing IAM or adding prune automation.
The existing explicit First Blood deploy step is idempotent and remains unchanged.

## Local and previews

`seed_local_missions.py` and `seed_season_scenarios.py` consume the shared collection so
local bootstrap and preview fixtures cannot drift from the operator catalog. Local still
uses the staging selector and loopback safeguards.
