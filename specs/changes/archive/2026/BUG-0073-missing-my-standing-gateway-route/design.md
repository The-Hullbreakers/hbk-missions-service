---
change_id: BUG-0073-missing-my-standing-gateway-route
artifact: design
status: implemented
updated: 2026-12-03
---

# Design — Caller-standing Gateway route

## Domain / Application

- Not affected. `GetMyStandingHandler` is already registered with
  `auth.Authenticate` in the composition mux and implements canonical
  `REQ-SCC-015`.

## Infrastructure (`template.yaml`)

- Additive `MissionsMyStandingRoute` immediately after
  `MissionsLeaderboardRoute`, reusing `*RouteProps` for the shared API and
  Lambda integration — identical wiring to neighboring mission routes.
- Authentication stays in the Go route middleware, not the template.
- `{season_id}` and `{category}` are single path segments and `me` is a
  literal suffix; the route cannot shadow or be shadowed by the parent
  `leaderboards/{category}` route.

## Test strategy

- `TEST-STG-MY-STANDING-ROUTE-001` (`tools/test-workflow-contract.sh`):
  extracts the five-line `MissionsMyStandingRoute:` block with `sed` and
  asserts the exact `Type`, `<<: *RouteProps`, and `RouteKey` lines — a
  static template contract with no AWS calls.
  `tools/tests/test-workflow-contract.test.sh` is a recognized test
  entrypoint that delegates to the same contract so the generic SDD
  validator sees the changed shell contract as test evidence.
- Focused Go evidence: existing `GetMyStanding` unit and HTTP integration
  tests keep the handler contract green; no Go code is touched.
- `sam validate --template-file template.yaml --region us-east-2` checks
  basic template validity.

## Security / cost

- No IAM, CORS, or authorization changes; the existing Go auth middleware
  remains the enforcement point. One additional route mapping is cost
  neutral. Rollback: delete the route block.
