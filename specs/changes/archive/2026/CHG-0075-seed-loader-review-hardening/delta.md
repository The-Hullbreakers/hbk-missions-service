# CHG-0075 delta — loader review hardening

Canonical action: `not_affected` (nearest capability
`seasonal-category-competition`; operator tooling only, no durable product
behavior). These requirements describe the loader itself.

## ADDED

- REQ-0075-001: `validate_target` MUST reject any destination table name
  outside the allowlist before any AWS call: remotely (ambient AWS) only
  `hbk-missions-stg` and `hbk-missions-preview-<slug>`; on HTTP loopback the
  same set plus `hbk-missions-local`.
- REQ-0075-002: `is_preview_owned` MUST claim only `CONTRACT`/`MERIT_CREDIT`
  rows whose `SK` starts with `preview-contract-`; rows starting with any
  other `preview-` prefix are foreign and never deleted.
- REQ-0075-003: `--apply` MUST converge through `converge_rows`: stale rows
  whose identity is also desired (divergent) are deleted first; all remaining
  deletes and conditional inserts then share `transact-write-items` batches
  of at most 100 actions.
- REQ-0075-004: On loopback, `--apply` MUST auto-create only
  `hbk-missions-preview-*` tables; any other allowed table MUST already exist
  or the load is rejected without writing. Remote destinations remain
  never-created as before.
- REQ-0075-005: Missing or malformed inputs MUST surface as clean rejections:
  a mid-season plan without its season row raises `ValueError`; preview-owned
  checks and active-user scans tolerate missing attributes; the CLI catches
  `KeyError`, `IndexError`, `TypeError` and `StopIteration` and reports the
  rejection cause.

## MODIFIED

- REQ-0074-003 (archived): preview-owned identity narrows from `preview-` to
  `preview-contract-`; every row the loader has ever emitted already matches
  the narrower prefix.

## Acceptance scenarios (BDD)

### Scenario: remote apply refuses a non-allowlisted table

When the operator runs `--scenario mid-season --table hbk-missions
--apply --confirm-remote`, Then the command exits non-zero before any AWS
call because `hbk-missions` is not an allowed destination.

### Scenario: remote apply refuses a missing table

When `--table hbk-missions-stg --apply --confirm-remote` targets a table that
does not exist remotely, Then the load is rejected and no `create-table` call
is issued.

### Scenario: a real preview-prefixed contract is never stale

Given an existing `CONTRACT` row `preview-experiment-1` that is not desired,
When `plan_load` runs, Then the row is tolerated as foreign and never
appears in the stale delete list.

### Scenario: divergent preview rows still converge atomically per batch

Given a desired row sharing identity with a divergent stale row, When
`converge_rows` runs, Then the stale delete commits in an earlier
transaction than the conditional insert of the same key.
