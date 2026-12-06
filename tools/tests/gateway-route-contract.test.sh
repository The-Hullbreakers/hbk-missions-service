#!/usr/bin/env bash
# Verifies documented missions routes are attached to the shared API Gateway.
set -euo pipefail

cd "$(dirname "$0")/../.."

TEMPLATE="template.yaml"
SERVER="internal/missions/composition/server.go"

# Prints every resource logical ID declared under the top-level Resources:
# section. Resource blocks start at exactly two spaces of indentation.
route_resource_names() {
  awk '
    /^Resources:/ { inres = 1; next }
    inres && /^[A-Za-z]/ { exit }
    inres && /^  [A-Za-z0-9_]+:$/ { name = $1; sub(/:$/, "", name); print name }
  ' "$TEMPLATE"
}

# Prints the full block for one resource, from its "  Name:" header until the
# next resource header or a new top-level section.
resource_block() {
  awk -v want="  $1:" '
    !inside && $0 == want { inside = 1; print; next }
    inside && ($0 ~ /^  [^ ]/ || $0 ~ /^[^ ]/) { exit }
    inside { print }
  ' "$TEMPLATE"
}

# A route resource is structurally valid when it is an
# AWS::ApiGatewayV2::Route exposing a /api RouteKey and either merges the
# shared RouteProps anchor (ApiId + integration target) or declares ApiId and
# Target explicitly, as the anchor-defining route does.
route_block_is_valid() {
  local block="$1"

  grep -Fq 'Type: AWS::ApiGatewayV2::Route' <<< "$block" &&
    grep -Eq 'RouteKey: [A-Z]+ /api/' <<< "$block" &&
    { grep -Fq '<<: *RouteProps' <<< "$block" ||
      { grep -Eq 'ApiId:' <<< "$block" && grep -Eq 'Target:' <<< "$block"; }; }
}

invalid_route_blocks() {
  local resource block

  while IFS= read -r resource; do
    [ -n "$resource" ] || continue
    block=$(resource_block "$resource")
    grep -Fq 'Type: AWS::ApiGatewayV2::Route' <<< "$block" || continue
    if ! route_block_is_valid "$block"; then
      printf 'missing or invalid Gateway route: %s\n' "$resource"
    fi
  done < <(route_resource_names)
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

# TEST-INF-MCF-018-001: the expire-evidence lifecycle rule must bound
# noncurrent versions left behind by deletes on the versioned bucket.
lifecycle_versioning_violations() {
  local rule
  rule=$(sed -n '/Id: expire-evidence/,+8p' "$TEMPLATE")
  grep -Fq 'NoncurrentVersionExpiration' <<< "$rule" ||
    echo 'expire-evidence lifecycle missing NoncurrentVersionExpiration'
  grep -Fq 'NoncurrentDays:' <<< "$rule" ||
    echo 'expire-evidence lifecycle missing bounded NoncurrentDays'
}

collect_gateway_route_violations() {
  invalid_route_blocks
  route_inventory_drift
  duplicate_template_routes
  lifecycle_versioning_violations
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
