---
change_id: BUG-0076-missions-gateway-route-reconciliation
change_title: Reconcile documented missions Gateway routes
status: archived
validation_status: passed
final_human_approval: approved
risk: L2
context_scope: none
canonical_action: not_affected
change_action: create_delta
canonical_paths:
  - specs/capabilities/mission-board/spec.md
  - specs/capabilities/mission-contract-fulfillment/spec.md
  - specs/capabilities/seasonal-category-competition/spec.md
change_path: specs/changes/archive/2026/BUG-0076-missions-gateway-route-reconciliation/
archive_path: specs/changes/archive/2026/BUG-0076-missions-gateway-route-reconciliation/
verified_at: 2026-12-04
source_revision: e51a6d784f6e4e1784c8103bff989d4cae55147e + reviewed working-tree diff
reviewer: user
residual_risk: shared gateway deploy and post-merge STG verification remain required; static wiring parity cannot prove future handlers retain authentication wrappers; the separate healthz path mismatch, shared Gateway authorizer defense-in-depth, and pre-existing cookie/CSRF posture remain follow-up/operational risks
base_commit: e51a6d784f6e4e1784c8103bff989d4cae55147e (origin/staging)
feature_branch: feature/BUG-0076-missions-gateway-route-reconciliation
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_FIX_BUG_WORKFLOW
  - WORKFLOW-COMMON_REST_API_DESIGN_WORKFLOW
  - WORKFLOW-GO_REST_API_WORKFLOW
  - WORKFLOW-COMMON_AWS_LAMBDA_REST_WORKFLOW
execution_mode: sequential
max_parallel_agents: 1
---

# BUG-0076 — Reconcile documented missions Gateway routes

## Defect and approval

STG reports browser access-control errors for
`POST /api/v1/missions/contracts/{contract_id}/start` from
`https://app-stg.thehullbreakers.com`. Live reproduction shows the CORS error is
a symptom rather than the root cause: the `OPTIONS` preflight returns `204`
with `Access-Control-Allow-Origin: https://app-stg.thehullbreakers.com`, while
the actual `POST` returns the generic API Gateway `404 {"message":"Not Found"}`
without CORS headers. Existing declared business routes such as
`GET /api/v1/missions/contracts` reach the Lambda and return `401` with the
expected CORS header when unauthenticated.

AWS route inspection for the shared staging HTTP API confirmed that the live
Gateway route inventory exactly matches `template.yaml` and that the contract
lifecycle routes are absent. The authenticated Go handlers and canonical/API
contracts already exist. Root cause: the SAM template never declared the
corresponding `AWS::ApiGatewayV2::Route` resources. This is the same defect
class as CHG-0059, CHG-0061, CHG-0062, and BUG-0073, broadened to reconcile
the remaining documented mux/API routes instead of repairing one route at a
time.

Gate 1 was approved by the user on 2026-12-04 in the main Devin session for
the bounded plan: L2 template-only reconciliation in
`hbk-missions-service`; add the 16 missing documented Gateway routes; static
route-contract RED/GREEN evidence; focused and repository verification;
documentation, cleanup, security, and independent diff review; final human
review before consolidation or delivery. No Go, CORS, IAM, frontend,
shared-infrastructure, deployment, merge, or unrelated route changes are
authorized.

## Scope and risk

L2 because the repair exposes existing documented authenticated public API
operations through API Gateway. `canonical_action: not_affected`: the owning
capability specs already state the required behavior, so no canonical product
requirement changes. `change_action: create_delta` records the operational
boundary repair.

Owned implementation paths are:

- `template.yaml`
- `tools/tests/gateway-route-contract.test.sh`
- `tools/test-workflow-contract.sh` (test harness only; invokes the route contract from the existing CI-invoked contract)
- this active change folder

`specs/index.md` is owned only for the normal final active/archive index
update. Existing unrelated working-tree seed-preview changes in the main
checkout are not part of this change; implementation is isolated in
`/Users/chiro/Projects/HBK/hbk-missions-service-bug-0076`.

## Route reconciliation scope

The missing documented routes are:

- `GET /api/v1/missions/offers/{offer_id}`
- `GET /api/v1/missions/review-queue`
- `GET /api/v1/missions/contracts/{contract_id}`
- `GET /api/v1/missions/contracts/{contract_id}/disputes`
- `GET /api/v1/missions/seasons/{season_id}/standings/history`
- `POST /api/v1/missions/contracts/{contract_id}/start`
- `POST /api/v1/missions/contracts/{contract_id}/submit`
- `POST /api/v1/missions/contracts/{contract_id}/approve`
- `POST /api/v1/missions/contracts/{contract_id}/reject`
- `POST /api/v1/missions/contracts/{contract_id}/abandon`
- `POST /api/v1/missions/contracts/{contract_id}/leave`
- `POST /api/v1/missions/contracts/{contract_id}/disputes`
- `POST /api/v1/missions/contracts/{contract_id}/disputes/{dispute_id}/resolve`
- `POST /api/v1/missions/contracts/{contract_id}/confirm-invitation`
- `POST /api/v1/missions/contracts/{contract_id}/decline-invitation`
- `PUT /api/v1/missions/policies/active-contract-limit`

## Acceptance scenarios

### SCN-STG-MISSIONS-GATEWAY-ROUTES — Documented operations reach the service

Given a documented missions API operation is already implemented behind
authentication, when a browser or client calls that operation through the
shared API Gateway, then the Gateway forwards it to the missions Lambda rather
than returning a Gateway 404, and an unauthenticated caller receives the
service's existing authentication response.

### SCN-STG-MISSIONS-GATEWAY-NEIGHBORS — Existing routes remain unchanged

Given the already deployed missions routes, when the reconciliation is applied,
then their route keys, integration target, authentication behavior, and error
vocabulary remain unchanged.

## Non-goals

- No Go mux, handler, domain, application, persistence, IAM, CORS, frontend,
  or shared-infrastructure changes.
- No repair of the separate `/api/v1/missions/healthz` template/service path
  mismatch.
- No claim of authenticated live success before deployment; post-merge STG
  verification should move unauthenticated probes from Gateway `404` to the
  service authentication response, normally `401`.
- No broader redesign of route names, resource semantics, or contract versions.
- No consolidation of unrelated legacy active changes.

## Layer gates / verification

Domain and application: not affected. Boundary RED:
`TEST-STG-MISSIONS-GATEWAY-ROUTES-001` in
`tools/tests/gateway-route-contract.test.sh` statically asserts each exact route
resource block, shared integration, duplicate detection, and bidirectional
mux/template inventory. GREEN support: existing focused Go unit/HTTP evidence
remains green. `sam validate` and `sam build` validate the
template/package. Local startup verifies representative service mux behavior;
the imported shared API route mapping itself is covered by the static contract
because it is not locally deployable as a standalone API resource.

Security review is required because the change exposes documented public API
operations at the shared Gateway boundary. The routes reuse `*RouteProps` and
existing Go authentication/authorization middleware; no new credentials, CORS
origins, IAM actions, or unauthenticated behavior are introduced. Coverage and
mutation are expected `none` because no Go business logic changes. Rollback is
removal of the additive route resources.

## Final outcome — 2026-12-04

- `validation_status: passed`; explicit user approval received for final
  closure/archive and the commit/push/PR request to staging.
- Verified scope: `template.yaml` adds exactly 16 additive documented route
  resources; `tools/tests/gateway-route-contract.test.sh` adds
  `TEST-STG-MISSIONS-GATEWAY-ROUTES-001`; CI-invoked
  `tools/test-workflow-contract.sh` runs that contract; this change folder
  carries the L2 evidence.
- Verification evidence: RED route-contract failure, GREEN workflow contract,
  mutation probes for removed/duplicate/drifted routes, focused and full Go
  unit/integration/race suites, local startup and 16 unauthenticated `401`
  probes, `sam validate`, `sam build`, `git diff --check`, structural SDD
  validation, and final independent security/PR reviews are recorded in
  `tasks.md`.
- `canonical_action: not_affected` retained — the canonical mission-board,
  mission-contract-fulfillment, and seasonal-category-competition behavior
  already documented these routes. No canonical spec text changed and no
  durable context snapshot was initialized (`context_scope: none`).
- Residual risk: shared-gateway deployment and post-merge STG verification
  remain required. The static contract proves checked-in wiring parity but
  cannot prove future handlers retain authentication wrappers. The separate
  healthz mismatch, shared Gateway authorizer defense-in-depth, and
  pre-existing cookie/CSRF posture remain documented follow-up/operational
  risks.
