---
change_id: BUG-0076-missions-gateway-route-reconciliation
artifact: delta
status: active
updated: 2026-12-04
---

# Delta — Reconcile documented missions Gateway routes

## What Is Changing

### Deployment template (operational)

`template.yaml` gains additive `AWS::ApiGatewayV2::Route` resources for the 16
documented missions API operations listed in `change.md`. Each resource reuses
the shared `*RouteProps` target so API Gateway forwards the request to the
existing missions Lambda integration. No route key already present in the
template is changed.

## MODIFIED

None — `canonical_action: not_affected`. Canonical mission-board,
mission-contract-fulfillment, and seasonal-category-competition behavior
already documents these operations. This delta only aligns the deployed
Gateway boundary with that existing behavior.

## BDD Scenarios

### SCN-STG-MISSIONS-GATEWAY-ROUTES — Documented operations reach the service

Given a documented missions API operation is already available to an
appropriately authenticated and authorized caller, when the caller uses that
operation through the shared public API, then the request reaches the missions
service and receives the operation's existing authentication, authorization,
validation, or business response rather than an API Gateway not-found response.

### SCN-STG-MISSIONS-GATEWAY-NEIGHBORS — Existing operations remain stable

Given an existing missions API operation already routed through the shared
public API, when the missing operations are connected, then the existing
operation keeps its current route, caller permissions, responses, and error
vocabulary.

## HTTP Boundary Changes

The following documented routes become reachable through the shared API
Gateway. Request/response bodies, status vocabulary, authentication, and
authorization are unchanged.

- Mission board: `GET /api/v1/missions/offers/{offer_id}`
- Seasonal competition: `GET /api/v1/missions/seasons/{season_id}/standings/history`
- Contract reads and moderation queue:
  - `GET /api/v1/missions/review-queue`
  - `GET /api/v1/missions/contracts/{contract_id}`
  - `GET /api/v1/missions/contracts/{contract_id}/disputes`
- Contract lifecycle:
  - `POST /api/v1/missions/contracts/{contract_id}/start`
  - `POST /api/v1/missions/contracts/{contract_id}/submit`
  - `POST /api/v1/missions/contracts/{contract_id}/approve`
  - `POST /api/v1/missions/contracts/{contract_id}/reject`
  - `POST /api/v1/missions/contracts/{contract_id}/abandon`
  - `POST /api/v1/missions/contracts/{contract_id}/leave`
- Disputes and invitations:
  - `POST /api/v1/missions/contracts/{contract_id}/disputes`
  - `POST /api/v1/missions/contracts/{contract_id}/disputes/{dispute_id}/resolve`
  - `POST /api/v1/missions/contracts/{contract_id}/confirm-invitation`
  - `POST /api/v1/missions/contracts/{contract_id}/decline-invitation`
- Policy administration: `PUT /api/v1/missions/policies/active-contract-limit`

## Error Vocabulary

Unchanged. The repair removes inappropriate generic Gateway `404` responses
for these documented routes; service-owned authentication, authorization,
validation, not-found, and business-state errors remain the source of truth.
