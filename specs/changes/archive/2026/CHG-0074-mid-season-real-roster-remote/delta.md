# CHG-0074 delta — real rosters, remote target, preview convergence

Canonical action: `not_affected` (nearest capability
`seasonal-category-competition`; operator tooling only, no durable product
behavior). These requirements describe the loader itself.

## ADDED

- REQ-0074-001: `--table` selects the destination table; without
  `--endpoint-url` it targets ambient AWS and `--apply` MUST require
  `--confirm-remote`, reusing the `is_remote_target` classification of
  `seed_missions.py`. Without `--table`, the fixed loopback preview table is
  used exactly as before.
- REQ-0074-002: `--users` takes a comma-separated roster; every listed id MUST
  exist and be `active` in `--users-table` (default `hbk-users`) or the load is
  rejected. Without `--users`, all active members of the users table are used
  as before.
- REQ-0074-003: The loader converges preview-owned rows — `CONTRACT` and
  `MERIT_CREDIT` items whose `SK` starts with `preview-` — by deleting rows
  absent from or divergent to the desired state and inserting missing ones.
  Rows not owned by the preview are never modified and never block the load.
- REQ-0074-004: Divergence in a non-preview-owned row with a desired identity
  (season, offer, definition) MUST still abort the load.
- REQ-0074-005: Remote destinations are never created; the table must already
  exist and pass the schema validation.
- REQ-0074-006: The dummy `test`/`test` credential pair is forced only for
  loopback endpoints; remote targets use ambient AWS CLI credentials.
- REQ-0074-007: Mid-season requires at least one eligible user (previously
  three); each competitor still receives one contract cycling categories.

## Acceptance scenarios (BDD)

### Scenario: remote apply without confirmation is refused

When the operator runs `--scenario mid-season --table hbk-missions-stg
--region us-east-2 --apply` without `--confirm-remote`,
Then the command exits non-zero naming `--confirm-remote` before any AWS call.

### Scenario: explicit roster replaces test leftovers

Given local `hbk-users` holds dozens of generated test accounts and one real
member,
When the operator runs `--scenario mid-season --users <real-id> --apply`,
Then the preview contains contracts only for the listed roster and every
listed id was verified active.

### Scenario: stale preview rows converge while real data survives

Given the destination holds preview contracts for users no longer eligible
plus a real `seed-*` contract and `PLAYER_*`/`RANKED_ACK` rows,
When the operator applies the scenario,
Then stale `preview-*` contracts and credits are deleted, desired rows are
inserted, and all foreign rows remain byte-identical.

### Scenario: unknown roster member is rejected

When `--users` lists an id missing or inactive in the users table,
Then the command fails before writing anything.

### Scenario: staging converges to the real active members

Given `hbk-missions-stg` has the mid-season preview with a departed member's
contract,
When the operator runs with `--table hbk-missions-stg --users-table
hbk-users-staging --region us-east-2 --apply --confirm-remote`,
Then the seven active members each hold one contract and the departed
member's preview rows are gone.
