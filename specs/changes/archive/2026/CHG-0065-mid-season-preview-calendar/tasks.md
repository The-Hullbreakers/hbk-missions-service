---
change_id: CHG-0065
artifact: tasks
status: archived
updated: 2026-11-28
---

# Tasks — Mid-season preview calendar

- [x] Gate 1 — complete plan approved by user (`si`, 2026-11-28); no commits,
      pushes, cloud writes, or restarts; preserve dirty prior work; reviewer's
      preconfigured calendar row left intact.
- [x] Active delta artifacts written (change.md, delta.md, design.md, tasks.md).
- [x] RED (2026-11-28) — calendar pattern run: 8 tests, 7 failed
      (ModuleNotFoundError `season_scenario_calendar` ×4 planner; CLI
      `KeyError: 'calendar_pending'` and apply error via existing `main` ×3);
      transport run: 6 tests, 2 errors (ImportError
      `update_mid_season_calendar` ×2); existing tests stayed green.
- [x] Gate 3-BOUNDARY — PASS: CLI/local harness boundary only; new symbols
      imported inside Act (no import-only RED for CLI — it failed on missing
      `calendar_pending` behavior through real `main`); fakes only, no service
      core/API writes.
- [x] GREEN — `season_scenario_calendar.py`,
      `season_scenario_local.py::update_mid_season_calendar`,
      `seed_season_scenarios.py` wiring; full seeds discover 46/46 pass.
- [x] BLUE — line counts 39/110/81/102/110/119 all <150; ASCII; docs updated;
      test env isolation fixed (`mock.patch.dict(os.environ)`), suite re-run
      46/46.
- [x] Final verification — seeds suite 46/46; real dry-run on shared :8000
      rejected safe conflict (live table holds unrelated rows), no writes;
      isolated ephemeral-container smoke passed end-to-end (dry-run read-only,
      legacy apply 21/7, repeat idempotent; own container stopped via trap);
      `git diff --check` clean; repo `tools/validate-sdd-change.sh` is the Go
      CI gate (no --risk/--files, attempted container recreate, name conflict
      on hbk-missions-s3-test — not re-run); catalog validator
      `--risk L2 --files <11 paths>` PASS.
- [x] Final gate / consolidation — user approved final review
      (`si`, 2026-11-28); canonical REQ-SCC-019 and index updated; change moved
      to specs/changes/archive/2026/CHG-0065-mid-season-preview-calendar/.
