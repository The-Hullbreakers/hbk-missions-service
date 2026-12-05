# English catalog translations

Each JSON file contains `translations`: version-bound records with
`DefinitionCode`, `DefinitionVersion`, an exact Spanish `SourceSpanish`
snapshot, and an `English` snapshot. Each snapshot contains `Title`,
`Description`, ordered `Rules`, and `Objectives` with `ObjectiveID`, `Name`,
and `Description`. IDs and reward values never translate.

The current translation set covers the 18 HBK catalogs (203 missions) plus the
manually maintained `intro-first-contact` record. The seed translator verifies
every Spanish field against the source catalog and rejects a missing, duplicate,
stale, incomplete, economically changed, or conflicting entry before publication.
New rows are written bilingually; no legacy translation backfill is part of this
catalog path.

Approval of wording is a content decision separate from authorization to write a
shared table. Use the seed dry-run output and operator confirmation before any
remote apply.
