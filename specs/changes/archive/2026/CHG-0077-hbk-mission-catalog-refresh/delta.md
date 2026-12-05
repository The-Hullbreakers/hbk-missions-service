# Delta — mission-board catalog tooling

Canonical action: `not_affected`. The service's durable mission-board behavior does
not change; this delta records executable operator/catalog behavior only.

## ADDED

- REQ-0077-001: The default seed collection contains every environment-eligible HBK
  catalog mission plus First Blood, rejects duplicate definition codes across files,
  and validates every catalog/translation before the first write.
- REQ-0077-002: Default staging/local synchronization writes each source catalog in
  its own transaction because DynamoDB transactions are limited to 100 operations.
- REQ-0077-003: Production default synchronization contains First Blood only because
  every `hbk-*` catalog is staging-only.
- REQ-0077-004: The prune operator command reports stale DEFINITION and OFFER rows in
  dry-run mode and deletes only exact retired legacy codes after explicit apply plus
  remote confirmation.
- REQ-0077-005: Prune keeps every mission code present in the environment-eligible
  seed collection, including `intro-first-contact`, skips foreign/future codes, and
  never targets other partitions.

## REMOVED

- Legacy generated racing catalogs and retired explicit PvP/competitive/team seed files
  are no longer canonical operator content.
- Obsolete legacy translations and tests that only prove retired content are removed.

## Acceptance scenarios

@US-0077-001 @REQ-0077-001 @SCN-0077-001
Scenario: Operator validates the complete staging catalog before publication
  Given the 203 HBK missions and First Blood have source-bound English text
  When the operator validates the default staging seed collection
  Then 204 unique mission definitions are accepted before any write is attempted

@US-0077-001 @REQ-0077-003 @SCN-0077-002
Scenario: Production receives only the introductory mission by default
  Given every new HBK catalog is marked staging-only
  When the operator renders the default production seed collection
  Then only First Blood is rendered

@US-0077-002 @REQ-0077-004 @SCN-0077-003
Scenario: Operator reviews stale mission cleanup before deleting it
  Given a table contains retired mission definitions and offers plus First Blood
  When the operator runs the prune command without apply
  Then the retired rows are reported and no row is deleted

@US-0077-002 @REQ-0077-005 @SCN-0077-004
Scenario: Cleanup preserves current missions and business history
  Given a table contains current missions, retired missions, contracts and seasons
  When the operator intentionally applies the prune command
  Then only retired DEFINITION and OFFER rows are deleted
