# CHG-0072 - Sequential tasks

One owner, no parallel tracks. Every task records actual result and
the next action before moving to the next wave.

| Task - outcome | Owner / wave / dependency | RED and verification | Next |
| --- | --- | --- | --- |
| T-0072-001 - Specify recipient standing read and compatibility | Lead / 1 / Gate 1 | Approved active delta; no consumer removed | Gate 2 review |
| T-0072-002 - Prove Application behavior fails without recipient query | Tester / 2 / Gate 2 | TEST-0072-001 RED recorded — `undefined: application.NewGetRecipientStandingHandler` | Gate 3-APPLICATION |
| T-0072-003 - Complete Application query | Coder / 3 / Gate 3-APPLICATION | TEST-0072-001 GREEN — 4/4 pass; application suite green | Boundary RED |
| T-0072-004 - Prove HTTP/auth boundary before outer code | Tester / 4 / Application gate | TEST-0072-002 RED — `undefined: missionhttp.RecipientStandingHandler`; TEST-0072-003 RED — 404 route missing through real composition | Gate 3-BOUNDARY |
| T-0072-005 - Wire additive route and verify existing consumers | Coder / 5 / Boundary RED | TEST-0072-002/003 GREEN — all pass; TEST-0072-004 regression PASS on overall/category/me/history/statistics | E2E |
| T-0072-006 - Verified quality and suites | Tester / 6 / GREEN | `make unit-tests` 5/5 ok; `make integration-tests` 8/8 ok; tagged suite green except pre-existing `TestSeasonScenarioReaders` env failure (verified on base); gofmt/vet clean; docs updated | Human review |
| T-0072-007 - Consolidate approved owner | Lead / 7 / final review | REQ-SCC-022 merged into `seasonal-category-competition/spec.md`, index updated, archive after explicit owner approval | Done |

TEST-0072-001..003 REDs are recorded in `verification.md` before the
mapped production writes. Each RED must fail for absent behavior,
not an environment/fixture error. Standalone tests own their
resources; no test may delete the persistent preview tables.
