---
change_id: BUG-0076-missions-gateway-route-reconciliation
artifact: design
status: active
updated: 2026-12-04
---

# Design — Reconcile documented missions Gateway routes

## Domain / Application

Not affected. The route repair does not change mission, contract, season,
standing, dispute, invitation, review, offer, or policy business rules.
Existing application use cases and interface handlers remain the behavior
source.

## Infrastructure (`template.yaml`)

Add one additive route resource per missing documented operation. Resource
names follow the existing `Missions*Route` naming convention:

| Resource | RouteKey |
| --- | --- |
| `MissionsGetOfferRoute` | `GET /api/v1/missions/offers/{offer_id}` |
| `MissionsReviewQueueRoute` | `GET /api/v1/missions/review-queue` |
| `MissionsContractDetailRoute` | `GET /api/v1/missions/contracts/{contract_id}` |
| `MissionsStartContractRoute` | `POST /api/v1/missions/contracts/{contract_id}/start` |
| `MissionsSubmitContractRoute` | `POST /api/v1/missions/contracts/{contract_id}/submit` |
| `MissionsApproveContractRoute` | `POST /api/v1/missions/contracts/{contract_id}/approve` |
| `MissionsRejectContractRoute` | `POST /api/v1/missions/contracts/{contract_id}/reject` |
| `MissionsAbandonContractRoute` | `POST /api/v1/missions/contracts/{contract_id}/abandon` |
| `MissionsLeaveContractRoute` | `POST /api/v1/missions/contracts/{contract_id}/leave` |
| `MissionsRaiseDisputeRoute` | `POST /api/v1/missions/contracts/{contract_id}/disputes` |
| `MissionsResolveDisputeRoute` | `POST /api/v1/missions/contracts/{contract_id}/disputes/{dispute_id}/resolve` |
| `MissionsListDisputesRoute` | `GET /api/v1/missions/contracts/{contract_id}/disputes` |
| `MissionsConfirmInvitationRoute` | `POST /api/v1/missions/contracts/{contract_id}/confirm-invitation` |
| `MissionsDeclineInvitationRoute` | `POST /api/v1/missions/contracts/{contract_id}/decline-invitation` |
| `MissionsUpdateActiveContractLimitRoute` | `PUT /api/v1/missions/policies/active-contract-limit` |
| `MissionsStandingsHistoryRoute` | `GET /api/v1/missions/seasons/{season_id}/standings/history` |

Each resource uses `Type: AWS::ApiGatewayV2::Route` and the existing
`<<: *RouteProps` target. Authentication and authorization remain in the Go
composition middleware. Literal/parameterized route relationships do not
introduce shadowing: API Gateway selects the most specific matching route, and
the added nested contract routes are distinct from the parent
`/contracts/{contract_id}` route.

## Test strategy

- `TEST-STG-MISSIONS-GATEWAY-ROUTES-001`
  (`tools/tests/gateway-route-contract.test.sh`, folded into the CI-invoked
  `tools/test-workflow-contract.sh` and run through
  `bash tools/tests/test-workflow-contract.test.sh`): static data-driven
  contract asserting every required resource block has the exact type, shared
  integration anchor, and route key. It also detects duplicate template route
  keys and compares the bidirectional mux/template `/api` route inventory so
  future drift fails CI; the documented
  pre-existing `/api/v1/missions/healthz` mismatch is the single explicit
  exception because it is outside this approved repair. RED happens before
  `template.yaml` is edited and uses no AWS calls or mutations.
- Focused existing Go evidence covers the already implemented behavior in
  lifecycle, detail, offer, review queue, standings history, invitation,
  dispute, and policy tests. The template repair does not unlock new Go code.
- `sam validate --template-file template.yaml --region us-east-2` checks IaC
  validity and `sam build --template-file template.yaml` checks packaging.
- Local startup/probe evidence uses the real Go composition entry point to
  confirm representative routes are authenticated service routes rather than
  unknown mux routes. The shared API Gateway attachment cannot be locally
  deployed because the API is imported, so the static IaC contract is the
  boundary evidence for the route mapping.

## Security / cost / rollback

No new Lambda, integration, IAM statement, secret, authorizer, CORS origin, or
unauthenticated behavior is introduced. The added API Gateway route mappings
are cost-neutral at this scale and reuse one existing Lambda integration.
Rollback is removal or revert of the additive route resources.

Known excluded risk: `GET /api/v1/missions/healthz` is already present in the
template but the Go mux owns `/healthz`; that separate path mismatch is not
expanded into this approved scope.
