---
change_id: BUG-0073-missing-my-standing-gateway-route
artifact: delta
status: implemented
updated: 2026-12-03
---

# Delta — Caller-standing Gateway route

## What Is Changing

### Deployment template (operational)

- `template.yaml` gains `MissionsMyStandingRoute`
  (`AWS::ApiGatewayV2::Route`, `<<: *RouteProps`,
  `RouteKey: GET /api/v1/missions/seasons/{season_id}/leaderboards/{category}/me`)
  immediately after `MissionsLeaderboardRoute`, wiring the existing
  authenticated caller-standing handler to the shared API Gateway
  integration.

## MODIFIED

None — `canonical_action: not_affected`. Canonical `REQ-SCC-015` and the API
contract already define the endpoint; this delta only restores the deployed
Gateway boundary.

## BDD Scenarios

### SCN-BUG-0073-MY-STANDING-ROUTE — Caller standing GET reaches the Lambda

Given the SAM template, when API Gateway routes are declared, then
`MissionsMyStandingRoute` maps
`GET /api/v1/missions/seasons/{season_id}/leaderboards/{category}/me` onto
the shared Lambda integration (`*RouteProps`), so the request reaches
authentication rather than a generic Gateway 404.

## HTTP Boundary Changes

- `GET /api/v1/missions/seasons/{season_id}/leaderboards/{category}/me` —
  route now reaches the existing authenticated handler. Business behavior,
  auth, and error vocabulary are unchanged.

## Error Vocabulary

- Unchanged — no new codes.
