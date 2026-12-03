---
change_id: BUG-0073-missing-my-standing-gateway-route
change_title: Restore the staging caller-standing Gateway route
status: archived
validation_status: passed
final_human_approval: approved
risk: L2
context_scope: none
canonical_action: not_affected
change_action: create_delta
canonical_paths:
  - specs/capabilities/seasonal-category-competition/spec.md
change_path: specs/changes/archive/2026/BUG-0073-missing-my-standing-gateway-route/
archive_path: specs/changes/archive/2026/BUG-0073-missing-my-standing-gateway-route/
verified_at: 2026-12-03
source_revision: 094deb03219de255c1e3b50d656e11a482661948 + reviewed working-tree diff
reviewer: user
residual_risk: static route contract cannot detect unrelated template/mux drift; shared gateway deploy and post-merge STG verification remain required; broader missing-route audit is a separate follow-up
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-GO_REST_API_WORKFLOW
execution_mode: sequential
max_parallel_agents: 1
feature_branch: feature/BUG-0073-missing-my-standing-gateway-route
base_commit: 094deb03219de255c1e3b50d656e11a482661948 (origin/staging)
---

# BUG-0073 - Restore the staging caller-standing Gateway route

## Defect and approval

STG reports browser CORS errors for
`GET /api/v1/missions/seasons/{season_id}/leaderboards/{category}/me?track=INDIVIDUAL`.
Live verification shows the error is a symptom, not the cause: `OPTIONS`
returns `204` with `Access-Control-Allow-Origin:
https://app-stg.thehullbreakers.com`, while the `GET` returns the generic
API Gateway `404 {"message":"Not Found"}`. The shared API route list and the
`hbk-missions-staging` stack resources confirm that
`GET /api/v1/missions/seasons/{season_id}/leaderboards/{category}/me` is
absent. The neighboring `GET .../leaderboards/{category}` route reaches the
Lambda and returns the existing `401` authentication response.

The authenticated Go handler and canonical contract already exist:
`internal/missions/composition/server.go` registers
`GetMyStandingHandler` under `auth.Authenticate`, and canonical
`REQ-SCC-015` plus `docs/API-CONTRACT.md` document the endpoint. Root cause:
`template.yaml` never declared the API Gateway route, the same defect class
as CHG-0059/CHG-0061/CHG-0062.

Gate 1 approved by the user on 2026-12-03 in the main Devin session for the
bounded plan: L2 template-only repair in `hbk-missions-service`; add
`MissionsMyStandingRoute`, static route-contract coverage, focused existing
handler checks, `sam validate`, security/cleanup/final review; no Go, CORS,
IAM, frontend, shared-infrastructure, STG deployment, merge, or unrelated
route changes.

## Scope and risk

L2 because the repair exposes an existing authenticated public API boundary
through API Gateway. `canonical_action: not_affected`: the capability spec
already states the required behavior, so no canonical requirement changes.
`change_action: create_delta` records the operational boundary repair.
Owned paths are `template.yaml`, `tools/test-workflow-contract.sh`,
`tools/tests/test-workflow-contract.test.sh`, and this active change folder.

## Acceptance scenarios

- `template.yaml` declares `MissionsMyStandingRoute`
  (`AWS::ApiGatewayV2::Route`, `<<: *RouteProps`,
  `RouteKey: GET /api/v1/missions/seasons/{season_id}/leaderboards/{category}/me`)
  so the request reaches the shared Lambda integration and existing Go
  authentication instead of a Gateway 404.
- All neighboring routes remain unchanged.
- The static workflow contract proves the route block without AWS calls.

## Non-goals

- No broader audit or repair of other missing Gateway routes.
- No changes to the Go mux, handler, auth, CORS, IAM, frontend, or shared
  infrastructure.
- No claim of authenticated live success; post-deploy unauthenticated
  verification should move from Gateway `404` to the handler's `401`.

## Layer gates / verification

Domain and application: not affected. Boundary RED:
`TEST-STG-MY-STANDING-ROUTE-001` in `tools/test-workflow-contract.sh` asserts
the exact route block. GREEN support: existing `GetMyStanding` unit and
integration tests remain green. `sam validate` checks template syntax.
Security: the route reuses `*RouteProps` and Go `auth.Authenticate`; no new
trust or IAM surface. Rollback: remove the route resource.

## Final outcome — 2026-12-03

- `validation_status: passed`; explicit user approval received for final
  closure/archive and the commit/push/PR request to staging.
- Verified scope: `template.yaml` adds only `MissionsMyStandingRoute`;
  `tools/test-workflow-contract.sh` adds `TEST-STG-MY-STANDING-ROUTE-001`;
  `tools/tests/test-workflow-contract.test.sh` provides the recognized test
  entrypoint; this change folder carries the L2 evidence.
- Verification evidence: RED route-contract failure, GREEN workflow contract,
  focused and full Go unit/integration/race suites, coverage gate, `sam
  validate`, `sam build`, local `cmd/hbk-missions-service` `/readyz` and
  unauthenticated `/me` `401` check, `git diff --check`, and independent
  security/PR reviews are recorded in `tasks.md`.
- `canonical_action: not_affected` retained — canonical `REQ-SCC-015` and the
  API contract already define the endpoint; this change restored deployed
  Gateway wiring only. No canonical spec text changed and no durable context
  snapshot was initialized.
- Residual risk: post-merge STG verification must confirm the route reaches
  the handler (`401` unauthenticated instead of Gateway `404`), and the
  broader template↔mux route drift remains a separate follow-up audit.
