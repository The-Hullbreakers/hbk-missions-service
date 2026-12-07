---
change_id: CHG-0084
title: Season preview rosters from real HandlerName users on a remote users table
status: archived
archive_path: specs/changes/archive/2026/CHG-0084-preview-remote-users-roster/
verified_at: 2026-12-07
source_revision: 5abf88b9c7af92dd05f746736cc9d39ad015db0e
risk: L2
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
execution_mode: sequential
primary_workflow: WORKFLOW-COMMON_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
base_commit: bc2789eec72fcf4e40ecd563c06378bdd9cd96b3
context_scope: none
---

# CHG-0084 — Real-username rosters sourced remotely for local season previews

## User story

US-0084-001: As a maintainer running a staging-auth local stack, I want the
mid-season preview loader to read the competitor roster from the real users
table of the target environment (for example `hbk-users-staging` in
`us-east-2`) while still writing preview rows to my local DynamoDB endpoint,
so local previews show the same real players that staging serves.

US-0084-002: As a maintainer, I want the roster to consist of real player
usernames (`HandlerName`) rather than internal user-profile ids, so preview
contracts, merit credits and leaderboard rows carry the identities the game
actually displays.

## Origin and approval

Recovered work: commit `1406e2c` ("Seed mid-season previews with real user
rosters", authored 2026-12-04) was left unmerged on
`feature/seed-preview-real-usernames`. It extends CHG-0074 (real rosters,
guarded remote target) and CHG-0075 (loader hardening), both archived. The
complete plan — `--users-remote`/`--users-region` decoupling of the roster
source from the destination, `HandlerName`-based roster identity, captured
ambient credentials for the remote users read, seed unit tests,
`docs/LOCAL-SEASON-PREVIEWS.md` and the AI catalog authoring guide — was
explicitly approved by the requester on 2026-12-07 before spec writes.

## Scope

- `scripts/seed_season_scenarios.py`: `--users-remote` and `--users-region`
  arguments; the users table is read through ambient AWS credentials (env
  captured before loopback dummy credentials are installed, with
  `AWS_ENDPOINT_URL*` overrides stripped) when `--users-remote` is set,
  otherwise through the destination endpoint as before; `--users-region`
  defaults to `--region`; `--users-table` is constrained to `hbk-users*`
  names.
- `scripts/season_scenario_local.py`: `active_users` projects and returns
  `HandlerName` values of active members instead of deriving ids from `PK`;
  members without a `HandlerName` are excluded.
- `scripts/seed_aws.py`: `AWS` accepts an optional `env` snapshot used for
  every `aws` CLI subprocess call.
- `tests/unit/seeds/`: coverage for `HandlerName` roster extraction,
  credential-env isolation, endpoint-override stripping, the
  `--users-remote`/`--users-region` wiring and the `hbk-users*` constraint.
- `tests/integration/testsupport/preview/seed.go` and
  `tools/test-mid-season-preview.sh`: users fixtures gained `HandlerName`
  (equal to the previous PK-derived id, keeping rosters identical) so the
  CI mid-season preview path keeps working under `HandlerName` rosters.
- `docs/LOCAL-SEASON-PREVIEWS.md`: remote roster source usage.
- `docs/AI-MISSION-CATALOG-AUTHORING.md` plus `docs/INDEX.md` and
  `seeds/README.md` pointers: L0 authoring guide for the mission catalog.

## Non-goals

- No writes to any `hbk-users*` table; user profiles remain read-only inputs.
- No changes to catalog seeding (`seed_missions.py` contract unchanged) or to
  production Lambda code, IAM, secrets, CI or dependencies.
- No change to the guarded remote-destination contract of CHG-0074/0075:
  `--apply` on ambient AWS still requires `--confirm-remote` and remote
  tables are never created.
