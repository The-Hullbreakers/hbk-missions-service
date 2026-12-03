# CHG-0072 - Verification record

Status: portfolio Gate 1/Gate 2 approved 2026-12-03 in the main
Devin session ("public user profile" plan) covering the complete
plan, spec, tests, mapped production scope and verification for this
repository. That recorded approval stands in for the per-layer Gate
3 human approvals mapped below; each gate records the exact mapped
files before production writes. Consolidation still requires the
final human review.

| ID | Layer / standalone planned command | RED reason |
| --- | --- | --- |
| TEST-0072-001 | Application: `go test ./tests/unit/missions/application -run TestRecipientStanding -count=1` | Recipient standing query missing |
| TEST-0072-002 | HTTP boundary (doubles): `go test ./tests/integration/http -run TestRecipientStanding -count=1` | HTTP handler missing after Application gate |
| TEST-0072-003 | HTTP route (real composition): `go test -tags=integration ./tests/integration/http -run TestRecipientStandingRoute -count=1` | Route/wiring missing after Application gate |
| TEST-0072-004 | Regression: existing leaderboard/overall/me/history/statistics tests | Existing public contract must survive |
| TEST-0072-005 | Suites: `make unit-tests`, `make integration-tests` | Whole-repo safety |

Demanded-layer decisions: no Domain RED — `ProjectOverallStandings`,
`BuildLeaderboard`, and `CompareStanding` already own the ranking
rules and no domain production file is mapped. No Infrastructure RED
— `SeasonStore`, `OverallCreditsStore`, and `MeritLedgerStore`
already satisfy `SeasonReader`, `OverallCreditsReader`, and
`LeaderboardReader`; the real adapters are exercised through
TEST-0072-003. Tests must not require another test layer's mutable
fixture. `tools/validate-sdd-change.sh` is not run unmodified
because it resets the shared test container; its steps are run
individually instead.

Gate 3-APPLICATION scope (covered by the 2026-12-03 approval):
`internal/missions/application/get_recipient_standing.go` only.

Gate 3-BOUNDARY scope (covered by the 2026-12-03 approval):
`internal/missions/interface/http/recipient_standing.go`, additive
wiring in `internal/missions/composition/server.go`, additive route
in `template.yaml`, and the `docs/API-CONTRACT.md` entry.

Records below are appended as each step completes.

## RED: TEST-0072-001 — Application recipient standing

T-0072-002 records the Application-layer RED under the approved
portfolio Gate 2.

- Test type: unit / Application layer; `package application_test`
  reuses `fakeLeaderboardSeasonReader` and `overallCreditsStub` and
  adds a fresh category-keyed `categoryStandingsStub` — no mutable
  fixture shared with another layer.
- File: `tests/unit/missions/application/recipient_standing_test.go`
  (107 lines, gofmt-clean).
- Command: `go test ./tests/unit/missions/application -run
  TestRecipientStanding -count=1` → exit 1, build failed.
- Failure: `undefined: application.NewGetRecipientStandingHandler`
  at lines 43, 67, 82, 98 — the four intended call sites only; all
  other imports, stubs and domain values resolved. No environment or
  tooling failure.
- Scenarios: overall+category ranks for a credited recipient
  (queries only the recipient's credited categories), absent
  recipient → `ErrStandingNotFound`, unknown season →
  `ErrSeasonNotFound` with the credits port untouched, credits
  reader failure propagation.
- Production files changed: none. Mapped future production only
  `internal/missions/application/get_recipient_standing.go` under
  Gate 3-APPLICATION (portfolio approval 2026-12-03).

## GREEN/BLUE: TEST-0072-001 — Application recipient standing

Gate 3-APPLICATION satisfied by the recorded 2026-12-03 portfolio
approval for only `internal/missions/application/
get_recipient_standing.go`. Production added only that file (107
lines, gofmt-clean); test file unchanged at 107 lines.

- Command: `go test ./tests/unit/missions/application -run
  TestRecipientStanding -count=1 -v` → PASS, 4/4 tests, exit 0.
- Independent layer check: `go test ./tests/unit/missions/application
  -count=1` → `ok`, exit 0; no regression in the Application suite.
- Value Object decision: no new VO — `RecipientStandingResult` and
  `RecipientCategoryStanding` are Application-layer result shapes;
  entries reuse `domain.LeaderboardEntry`.
- Ports/provider-neutrality: handler depends only on `SeasonReader`,
  `OverallCreditsReader`, `LeaderboardReader` — no DynamoDB, HTTP, or
  framework types in Application. Ranking reuses
  `domain.ProjectOverallStandings`, `domain.BuildLeaderboard`, and
  `domain.CompareStanding` unchanged; no domain production file.
- Behavior: season existence first; one credit read; overall rank
  from the REQ-SCC-020 projection; per-category rank via the same
  `ListStandings`+`BuildLeaderboard` path as the public leaderboard,
  queried only for the recipient's credited categories (sorted);
  absent recipient → `ErrStandingNotFound`.
- Application standalone gate: passed — green with in-memory port
  doubles and no resource dependency. Scope: exactly the one
  authorized production file.

## RED: TEST-0072-002 — HTTP recipient standing boundary

T-0072-004 records the Boundary RED under the approved Gate 2.

- Test type: boundary / HTTP with port doubles and the real auth
  middleware (`boundarySession`), plus a unit 401 pin; untagged
  `package http_test` files.
- Files: `tests/integration/http/recipient_standing_test.go`
  (149 lines, gofmt-clean) and
  `tests/unit/missions/interface/http/recipient_standing_test.go`
  (33 lines, gofmt-clean).
- Commands: `go test ./tests/integration/http -run
  TestRecipientStanding -count=1` → exit 1, build failed;
  `go test ./tests/unit/missions/interface/http -run
  TestRecipientStanding -count=1` → exit 1, build failed.
- Failure: `undefined: missionhttp.RecipientStandingHandler` at
  `recipient_standing_test.go:52` (integration) and `:23` (unit) —
  the intended missing adapter symbol only; doubles and fixtures
  resolved.
- Scenarios: `ReturnsRecipientRanks` (200 overall+category),
  `ErrorMapping` table (absent → 404 `STANDING_NOT_FOUND`, unknown
  season → 404 `SEASON_NOT_FOUND`, missing session → 401),
  `WithoutSessionFailsClosed` (401).
- Production files changed: none. Mapped future production
  `internal/missions/interface/http/recipient_standing.go` under
  Gate 3-BOUNDARY (portfolio approval 2026-12-03).

## RED: TEST-0072-003 — HTTP route through real composition

Same Gate 3-BOUNDARY scope; recorded after the HTTP handler GREEN so
the failure isolates the missing wiring.

- Test type: integration / public HTTP through real composition;
  `//go:build integration`, Testify only, one Act call per test.
- File: `tests/integration/http/recipient_standing_route_test.go`
  (122 lines, gofmt-clean).
- Fixture: `languageSessionServer` with `previewJourneySession`
  (external OIDC replaced only at the session boundary) seeds a
  fresh test-owned table on the dedicated
  `hbk-missions-dynamodb-test` container (`:18000`); the table is not
  dropped and never touches preview/original tables.
- Command: `DYNAMODB_TEST_ENDPOINT=http://localhost:18000
  AWS_EC2_METADATA_DISABLED=true go test -tags=integration
  ./tests/integration/http -run TestRecipientStandingRoute
  -count=1 -v` → FAIL, exit 1.
- Failure: route missing — `ReturnsRecipientRanksThroughComposition`
  expected 200 got 404; `AbsentRecipientReturns404` expected 404
  `STANDING_NOT_FOUND` got a non-JSON mux 404;
  `UnknownSeasonReturns404` same; `RequiresSession` expected 401 got
  404. All assertions fail only on the absent route; setup and
  seeding passed.
- Mapped future production: wiring in
  `internal/missions/composition/server.go` and the
  `MissionsRecipientStandingRoute` GET event in `template.yaml`.

## GREEN/BLUE: TEST-0072-002/003 — HTTP adapter and route

Boundary production touched exactly the authorized surfaces: new
`internal/missions/interface/http/recipient_standing.go` (77 lines,
gofmt-clean), two additive wiring lines in
`internal/missions/composition/server.go` (151→152 lines), and one
`MissionsRecipientStandingRoute` resource in `template.yaml`
(354→360 lines; `sam validate` passes — the `--lint` W1030 on
`SharedEventsTopicArn` is pre-existing on base and belongs to the
pending CHG-0057 scope). No unrelated file touched.

- Commands: `go test ./tests/unit/missions/interface/http -run
  TestRecipientStanding -count=1 -v` → PASS (401 pin);
  `go test ./tests/integration/http -run TestRecipientStanding
  -count=1 -v` → PASS (`ReturnsRecipientRanks`, `ErrorMapping`
  3/3 subtests); `DYNAMODB_TEST_ENDPOINT=http://localhost:18000
  AWS_EC2_METADATA_DISABLED=true go test -tags=integration
  ./tests/integration/http -run TestRecipientStandingRoute
  -count=1 -v` → PASS, 4/4 through real composition and owned
  `:18000` table.
- Value Object decision: no new VO — response reuses
  `leaderboardEntryResponse`; `recipientCategoryResponse` embeds it
  and adds only `category`.
- Error mapping: missing session 401, `ErrSeasonNotFound` →
  404 `SEASON_NOT_FOUND`, `ErrStandingNotFound` →
  404 `STANDING_NOT_FOUND`; `PublicCode` owns public codes.
- Privacy: response carries only the named recipient's public
  ranking facts — no other recipient, contract, evidence, or unit
  identifiers.
- Scope: exactly the authorized wiring; no existing endpoint, use
  case, or test removed. `git diff --check` clean.

## BLUE: suites, regression, quality — T-0072-005/006

- `make unit-tests` (`go test ./tests/unit/...`) → `ok` all 5
  packages, exit 0.
- `make integration-tests` (`go test -p=1 ./tests/integration/...`)
  → `ok` all 8 packages, exit 0.
- Tagged suite: `DYNAMODB_TEST_ENDPOINT=http://localhost:18000
  AWS_EC2_METADATA_DISABLED=true go test -tags=integration -p=1
  ./tests/integration/...` → all packages `ok` except
  `tests/integration/infrastructure/dynamodb`
  `TestSeasonScenarioReaders`, a PRE-EXISTING environmental
  failure: it hardcodes `http://localhost:8000` and the
  `hbk-missions-preview-mid-season` table via
  `scripts/seed_season_scenarios.py`; the :8000 preview dataset is
  not running. Verified identical failure on the stashed base —
  outside CHG-0072 scope (preview fixture owned by CHG-0055/0065
  lineage).
- Regression TEST-0072-004: `go test -tags=integration
  ./tests/integration/http -run 'Test(LeaderboardEndpoint|
  GetMyStanding|OverallStandings|SeasonStatistics|StandingsHistory)'
  -count=1` → all PASS; existing public contracts unchanged.
- Quality: `gofmt -l internal tests` clean; `go vet ./internal/...
  ./tests/...` clean; `go build ./...` clean; all new files ≤150
  physical lines (app 107, http 77, tests 149/122/107/33).
- Docs: `docs/API-CONTRACT.md` Competition section documents the
  route, response shape, and status codes.
- Note: `template.yaml` already lacked SAM routes for
  `leaderboards/{category}/me` and `standings/history` before this
  change — pre-existing gap recorded for the final review, not
  modified here.
- Remaining gates: final human review, canonical consolidation of
  REQ-SCC-022 into `seasonal-category-competition/spec.md`, and
  archive — all after approval.
