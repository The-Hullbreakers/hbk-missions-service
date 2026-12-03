---
change_id: CHG-0072-recipient-standing-read
change_title: Read one recipient's season standing
status: archived
validation_status: passed
final_human_approval: approved
risk: L2
context_scope: none
canonical_action: modify
change_action: create_delta
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
change_path: specs/changes/archive/2026/CHG-0072-recipient-standing-read/
archive_path: specs/changes/archive/2026/CHG-0072-recipient-standing-read/
verified_at: 2026-12-03
source_revision: 094deb0 plus reviewed CHG-0072 working diff
reviewer: user
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-GO_REST_API_WORKFLOW
execution: sequential
max_parallel_agents: 1
---

# CHG-0072 - Read one recipient's season standing

## Story and decision

US-0072-001 - Look up a competitor's season position: as an
authenticated member, I want to read one recipient's standing in a
season directly, so the public profile can show where that player
stands without scanning paginated leaderboards.

Portfolio Gate 1 and Gate 2 approved 2026-12-03 in the main Devin
session as part of the "public user profile" plan covering the
complete plan, spec, tests, mapped production scope and verification.
That recorded approval covers the per-layer Gate 3 decisions for the
mapped files in this change; evidence is recorded in
`verification.md`. "Recipient" means one identity-service user ID on
the INDIVIDUAL track; the response carries only that recipient's
public ranking facts.

## Scope and risk

Add an authenticated, read-only per-recipient standings query for one
season: the recipient's overall INDIVIDUAL rank (same projection as
`standings/overall`) plus one ranked entry per category bucket where
the recipient holds an INDIVIDUAL standing (same projection as
`leaderboards/{category}`). Everything is recomputed from the
immutable merit ledger through the existing ports; no new stored
ranking, no writes, no migrations.

L2: a new authenticated read route can silently show plausible
incorrect ranks or leak data beyond the requested recipient. No Go
production changes before the recorded Application RED and Boundary
RED. Tests use owned local resources (fresh unique DynamoDB Local
tables), not the persistent preview tables or production data.

## Consumer inventory and removal rule

The web app calls the paginated overall standings and the
per-category leaderboard plus `/me` readers; none is dead or approved
for removal. This change only adds a route. Before any cleanup,
re-audit all in-repo clients, templates, tests, docs, and known
external consumers; removal requires an explicitly approved REMOVED
delta.

## Rollback and ownership

Roll back only the additive route, use case, HTTP handler, SAM route,
and tests. The backend `template.yaml` owns the deployed SAM route.
UI/client changes belong to `hbk-web-app` under the same portfolio
change. No durable AI context snapshot is justified.

## Outcome

```yaml
status: archived
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
archive_path: specs/changes/archive/2026/CHG-0072-recipient-standing-read/
verified_at: 2026-12-03
source_revision: 094deb0 plus reviewed CHG-0072 working diff
validation_status: passed
reviewer: user
context_scope: none
context_reason: canonical behavior and archived evidence are sufficient; no durable cross-session AI context needed
residual_risk: pre-existing environmental TestSeasonScenarioReaders failure and missing SAM routes for leaderboards/{category}/me and standings/history recorded in verification.md; both predate this change and are outside its scope
```
