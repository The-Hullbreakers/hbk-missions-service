---
change_id: BUG-0066
title: Isolate the fixed mid-season preview calendar
status: archived
risk: L2
validation_status: passed
verified_at: 2026-11-28
source_revision: ea7106b plus reviewed BUG-0066 working diff
archive_path: specs/changes/archive/2026/BUG-0066-preview-calendar-isolation/
context_scope: none
canonical_action: modify
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
---

# Fix the local mid-season preview calendar

PR #4 exposed an inconsistent series ID, automatic rollover to an empty season,
and a calendar written before missing fixture rows. The user approved the
complete producer/consumer plan and tests before edits.

Keep `preview-mid-season` and all dependent IDs. Expose its optional
`preview_ends_at` timestamp without presenting a recurring `schedule`. The
existing Ranked countdown consumes that timestamp in the Web App. Do not
change routes, auth, the gateway, or data in shared or deployed environments.

## Outcome

The user approved final consolidation. Independent PR and scoped security
review found no blockers. Security role: none; only a display timestamp for
the fixed unofficial fixture is added to existing authenticated reads. No
snapshot: the canonical requirement and local guide cover the durable
behavior. Rollback: revert the fix and use an isolated, newly seeded preview
if needed; the prior loader may reject migrated rows. No shared data was
changed.
