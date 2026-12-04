#!/usr/bin/env bash
# Verifies documented missions routes are attached to the shared API Gateway.
set -euo pipefail

cd "$(dirname "$0")/../.."

TEMPLATE="template.yaml"
SERVER="internal/missions/composition/server.go"
ROUTE_CONTRACTS='MissionsGetOfferRoute|GET /api/v1/missions/offers/{offer_id}
MissionsReviewQueueRoute|GET /api/v1/missions/review-queue
MissionsContractDetailRoute|GET /api/v1/missions/contracts/{contract_id}
MissionsStartContractRoute|POST /api/v1/missions/contracts/{contract_id}/start
MissionsSubmitContractRoute|POST /api/v1/missions/contracts/{contract_id}/submit
MissionsApproveContractRoute|POST /api/v1/missions/contracts/{contract_id}/approve
MissionsRejectContractRoute|POST /api/v1/missions/contracts/{contract_id}/reject
MissionsAbandonContractRoute|POST /api/v1/missions/contracts/{contract_id}/abandon
MissionsLeaveContractRoute|POST /api/v1/missions/contracts/{contract_id}/leave
MissionsRaiseDisputeRoute|POST /api/v1/missions/contracts/{contract_id}/disputes
MissionsResolveDisputeRoute|POST /api/v1/missions/contracts/{contract_id}/disputes/{dispute_id}/resolve
MissionsListDisputesRoute|GET /api/v1/missions/contracts/{contract_id}/disputes
MissionsConfirmInvitationRoute|POST /api/v1/missions/contracts/{contract_id}/confirm-invitation
MissionsDeclineInvitationRoute|POST /api/v1/missions/contracts/{contract_id}/decline-invitation
MissionsUpdateActiveContractLimitRoute|PUT /api/v1/missions/policies/active-contract-limit
MissionsStandingsHistoryRoute|GET /api/v1/missions/seasons/{season_id}/standings/history'

route_block_is_valid() {
  local block="$1"
  local route_key="$2"

  grep -Fxq '    Type: AWS::ApiGatewayV2::Route' <<< "$block" &&
    grep -Fxq '      <<: *RouteProps' <<< "$block" &&
    grep -Fxq "      RouteKey: ${route_key}" <<< "$block"
}

mux_api_routes() {
  sed -n -e 's/.*mux\.Handle("\([A-Z][A-Z]*\) \(\/api\/[^"]*\)".*/\1|\2/p' \
    -e 's/.*mux\.HandleFunc("\([A-Z][A-Z]*\) \(\/api\/[^"]*\)".*/\1|\2/p' \
    "$SERVER" | sort -u
}

template_api_route_lines() {
  sed -n 's/^      RouteKey: \([A-Z][A-Z]*\) \(\/api\/.*\)$/\1|\2/p' "$TEMPLATE"
}

template_api_routes() {
  template_api_route_lines | sort -u
}

invalid_route_blocks() {
  local resource route_key block

  while IFS='|' read -r resource route_key; do
    [ -n "$resource" ] || continue
    block=$(sed -n "/^  ${resource}:\$/,+4p" "$TEMPLATE")
    if ! route_block_is_valid "$block" "$route_key"; then
      printf 'missing or invalid Gateway route: %s -> %s\n' "$resource" "$route_key"
    fi
  done <<< "$ROUTE_CONTRACTS"
}

route_inventory_drift() {
  local mux_routes gateway_routes

  mux_routes=$(mux_api_routes)
  # GET /api/v1/missions/healthz is a documented pre-existing template-only
  # mismatch and explicitly outside BUG-0076's approved scope.
  gateway_routes=$(template_api_routes | grep -v '^GET|/api/v1/missions/healthz$' || true)

  comm -23 <(printf '%s\n' "$mux_routes") <(printf '%s\n' "$gateway_routes") |
    sed 's/^/mux route missing from Gateway template: /'
  comm -13 <(printf '%s\n' "$mux_routes") <(printf '%s\n' "$gateway_routes") |
    sed 's/^/Gateway template route missing from mux: /'
}

duplicate_template_routes() {
  template_api_route_lines | sort | uniq -d | sed 's/^/duplicate Gateway template route: /'
}

collect_gateway_route_violations() {
  invalid_route_blocks
  route_inventory_drift
  duplicate_template_routes
}

# Arrange
[ -f "$TEMPLATE" ] || {
  echo "CONTRACT FAIL: $TEMPLATE does not exist" >&2
  exit 1
}
[ -f "$SERVER" ] || {
  echo "CONTRACT FAIL: $SERVER does not exist" >&2
  exit 1
}

# Act
violations=$(collect_gateway_route_violations)

# Assert
if [ -n "$violations" ]; then
  echo "$violations" >&2
  echo 'CONTRACT FAIL: template does not reconcile all documented missions Gateway routes' >&2
  exit 1
fi

echo 'Gateway route contract OK'
