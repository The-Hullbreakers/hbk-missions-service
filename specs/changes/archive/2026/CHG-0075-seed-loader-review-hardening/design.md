# CHG-0075 design — loader review hardening

## Destination name policy

`validate_target(endpoint, scenario, table)` keeps its signature and becomes
the single name gate, evaluated before any AWS object exists:

- Remote (`endpoint is None`): the explicit `--table` must fullmatch
  `^hbk-missions-(stg|preview-[a-z0-9-]+)$`. This admits the staging missions
  table and preview-named remote tables while rejecting `hbk-missions`,
  `hbk-missions-local`, `hbk-missions-evidence-stg`, `hbk-missions-outbox`,
  `hbk-users*` and every other name — including typos.
- Loopback: the resolved name (explicit `--table` or the fixed
  `hbk-missions-preview-<scenario>` default) must match the same pattern or
  equal `hbk-missions-local`, the documented local-stack destination.

A rejected name returns `None`, so the existing `parser.error` path reports
it before credentials, scans or writes. The allowlist is deliberately tight:
new environments extend the pattern explicitly rather than relying on
operator judgement.

## Preview-only loopback creation

`main()` already forbids remote creation. The same guard now also requires
the loopback table name to start with `hbk-missions-preview-` before
`create_preview_table` runs; `hbk-missions-local`/`hbk-missions-stg` on
loopback must pre-exist. A missing non-preview table is a clean `ValueError`
with no writes, matching the remote contract.

## Preview-owned prefix

`contract_for` has only ever emitted `preview-contract-<n>-<code>` and credit
SKs embed that contract id, so `is_preview_owned` requires the
`preview-contract-` prefix for `CONTRACT`/`MERIT_CREDIT` rows. Any other
`preview-*` SK — including a hypothetical real offer id — is foreign:
tolerated, never deleted. The check reads attributes defensively so a
malformed scan row cannot raise `KeyError`.

## Shared-transaction convergence

`converge_rows(aws, pending, stale)` replaces the separate
`delete_rows` + `insert_missing` pair on the apply path:

1. Stale rows whose `(PK, SK)` is also desired (content-divergent) are
   deleted first via the existing batched `delete_rows`, because DynamoDB
   forbids a `Delete` and a `Put` on the same item in one transaction.
2. All remaining deletes and the conditional `attribute_not_exists` puts are
   merged into `TransactItems` batches of at most 100 and committed
   together, so unrelated deletes and inserts no longer straddle separate
   transactions.

Loads above 100 combined actions still span multiple transactions; the
post-apply `plan_load` verification keeps detecting any partial state and a
rerun converges, so the residual is documented rather than eliminated.
`delete_rows`/`insert_missing` remain as tested primitives.

## Clean rejections

- `plan_mid_season_load` uses `next(..., None)` for the desired season row
  and raises `ValueError` when absent instead of `StopIteration`.
- `active_users` skips rows without string `PK`/`SK` attributes.
- The CLI `__main__` guard adds `KeyError`, `IndexError`, `TypeError` and
  `StopIteration` to the caught set and appends the error text, so operator
  mistakes report the cause instead of a bare traceback.

## Alternatives considered

- Denylist (`hbk-users*`, `*prod*`): rejected — an allowlist fails closed;
  unknown future table names are refused until explicitly admitted.
- A `--confirm-local` flag for `hbk-missions-local`: rejected — the name
  allowlist already confines loopback writes to known local tables, and the
  documented local-stack apply stays friction-free.
- One transaction per apply regardless of size: impossible — DynamoDB caps
  `TransactItems` at 100 and forbids same-key delete+put pairs.
