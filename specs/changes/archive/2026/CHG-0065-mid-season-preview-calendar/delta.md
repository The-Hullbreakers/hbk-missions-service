---
change_id: CHG-0065
artifact: delta
status: archived
updated: 2026-11-28
---

# Delta — Mid-season preview calendar

## What is changing

- `scripts/season_scenario_calendar.py` (new): `plan_mid_season_load` derives the
  fixed calendar — `StartsAt` anchored ten days before load when absent or on an
  exact legacy-unscheduled match, otherwise the stored start — plus the constant
  `ScheduleActiveDays 21` / `ScheduleOffDays 7` / series `preview-mid-season` / `0`
  durations, and reports whether a guarded legacy calendar upgrade is pending.
- `scripts/season_scenario_local.py`: `update_mid_season_calendar` issues one
  conditional `update-item` on the fixed table/key only: SET the five calendar
  attributes, condition `attribute_exists(PK)`, `State = :active`,
  `Official = :unofficial`, `attribute_not_exists` for all seven calendar
  attributes (including legacy week fields). No replacement, no other tables.
- `scripts/seed_season_scenarios.py`: mid-season runs the planner; dry-run JSON
  reports `calendar_pending`; `--apply` performs the guarded calendar update
  before `insert_missing` and keeps the strict post-apply verification.

## MODIFIED

REQ-SCC-019 (pending final approval): the local mid-season preview is anchored near
its competition midpoint with a 21-day active window and 7-day break; reapplying
preserves its anchor, and only an otherwise-matching, unscheduled legacy mid-season
fixture can gain missing calendar fields on explicit apply.

## BDD scenarios

- SCN-0065-001 — Anchor a new mid-season preview near its midpoint: given no stored
  season row, when the preview is planned, then the desired season carries
  `StartsAt` ten days before load plus the 21/7 calendar and series fields.
- SCN-0065-002 — Keep an existing anchor: given a stored scheduled season, when the
  preview is re-planned at a later date, then its stored `StartsAt` is retained and
  nothing is pending.
- SCN-0065-003 — Upgrade only an exact legacy match: given a stored season equal to
  the bare generated row, when the preview is planned or applied, then only the
  missing calendar fields are written under attribute-absence conditions; any
  partial, divergent, non-ACTIVE or unexpected data aborts with no writes.

## Error vocabulary

- Reuses the existing `ValueError` failure contract ("Preview has an invalid
  calendar start", "unexpected or divergent rows"); no new codes.
