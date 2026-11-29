---
change_id: BUG-0066
status: archived
---

# Tasks

- [x] T-0066-001: Carry an optional preview end without changing lifecycle policy (`development_layer: domain`).
- [x] T-0066-002: Prove calendar persistence ordering and HTTP preview behavior (`development_layer: boundary`, `depends_on_test_layer: none`).
- [x] T-0066-003: Add guarded persistence and legacy read compatibility (`development_layer: infrastructure`).
- [x] T-0066-004: Verify the unchanged route exposes the additive response field (`development_layer: interface`).
- [x] T-0066-005: Final human review approved on 2026-11-28; canonical
      REQ-SCC-019 and index consolidated; moved to
      specs/changes/archive/2026/BUG-0066-preview-calendar-isolation/
      (`development_layer: verification`).

## RED and Gate 3

- TEST-0066-001: `python3 -B -m unittest discover -s tests/unit/seeds -p
  test_mid_season_calendar_cli.py` failed on an observed `update-item` after
  simulated insert failure. Scope: seed CLI, calendar planner and transport.
- TEST-0066-002: `PREVIEW_TEST_DYNAMODB_ENDPOINT=http://127.0.0.1:56724 go test
  -tags=integration ./tests/integration/http -run '^TestMidSeasonPreviewCalendar$'
  -count=1` failed through real composition and isolated DynamoDB: the response
  contained a series and lacked `preview_ends_at`. Offers, statistics, contracts
  and leaderboard reads passed. Corrected the isolated fixture's category
  minimum from four to three before recording RED. Scope: season payload and
  DynamoDB mapping; no scheduler or route changes.
- Gate 3-BOUNDARY passed on 2026-11-28: both focused failures expose the approved
  missing behavior on untouched production code.
- LAYER-GATE-APPLICATION: not affected; no orchestration change. The preview
  uses the existing no-schedule scheduler behavior.

## GREEN and BLUE

- `python3 -B -m unittest discover -s tests/unit/seeds`: 42 passed.
- `go test ./tests/unit/missions/application -run '^TestSeasonScheduler_'`: passed.
- `go test ./tests/unit/...`: five Go unit-test packages passed.
- The isolated HTTP test passed on the old stored series and the migrated data:
  same season ID, offers, standings and contracts, with no successor on day 29.
  Subsequent CLI `--apply` reported `pending: 0` and `calendar_pending: false`.
- A second isolated database confirmed that fresh dry-run creates no table,
  fresh apply stores only the new calendar fields, the HTTP journey passes,
  and repeat apply has no pending rows.
- Moved the scheduler check to a separate integration test file, ran `gofmt`
  and `git diff --check`. All changed Go and Python code files are under 150 lines.
- Catalog SDD validator passed with the 17-path L2 manifest on the active
  artifacts (re-validated pre-archive; archive paths are outside its
  recognized scope). Web App passed 44 focused tests and the build.
  Independent PR review and scoped security review both completed with no
  blockers (security role: none — additive display timestamp only).
  Local-first validation facts retained above; all checks were run against
  owned ephemeral containers, never the shared platform.

## Retrospective domain verification

BUG-0066 did not run or record Gate 3-DOMAIN before GREEN. The boundary RED and
the later domain regression are not a historical Gate 3-DOMAIN. The follow-up
domain test verifies `TestSeason_PreviewEndDoesNotTriggerRecurringLifecycle` in
`tests/unit/missions/domain/season_schedule_transitions_test.go`: a nonofficial
`preview-mid-season` with `PreviewEndsAt` and no Schedule does not freeze,
finalize, or produce a successor at/after its displayed end — while existing
`TestSeason_ShouldFreeze_AtActiveWindowEnd`, `TestSeason_ShouldFinalize_AtOffSeasonEnd`
and `TestSeason_NextScheduledSeason` continue to assert normal eligibility.
Actual result (2026-11-28): `go test -v ./tests/unit/missions/domain -run
'^TestSeason_(PreviewEndDoesNotTriggerRecurringLifecycle|ShouldFreeze_AtActiveWindowEnd|ShouldFinalize_AtOffSeasonEnd|NextScheduledSeason)$'
-count=1` — 4/4 PASS. Recorded by the active follow-up
specs/changes/archive/2026/CHG-0067-preview-calendar-ci/.
