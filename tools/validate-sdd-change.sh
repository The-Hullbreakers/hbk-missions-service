#!/usr/bin/env bash
set -euo pipefail

# validate-sdd-change.sh verifies the minimum quality gates for an SDD change.

cd "$(dirname "$0")/.."

COMPOSE_FILE="docker-compose.test.yml"
DYNAMODB_TEST_PORT="${DYNAMODB_TEST_PORT:-18000}"
export DYNAMODB_TEST_ENDPOINT="${DYNAMODB_TEST_ENDPOINT:-http://localhost:${DYNAMODB_TEST_PORT}}"

start_dynamodb() {
	if ! command -v docker >/dev/null 2>&1; then
		return
	fi
	if ! docker info >/dev/null 2>&1; then
		return
	fi
	if [ ! -f "$COMPOSE_FILE" ]; then
		return
	fi

	docker compose -f "$COMPOSE_FILE" down --remove-orphans 2>/dev/null || true
	DYNAMODB_TEST_PORT="$DYNAMODB_TEST_PORT" docker compose -f "$COMPOSE_FILE" up -d
	trap 'docker compose -f "$COMPOSE_FILE" down --remove-orphans 2>/dev/null || true' EXIT

	for _ in $(seq 1 30); do
		if curl --silent --max-time 1 "$DYNAMODB_TEST_ENDPOINT" >/dev/null 2>&1; then
			return
		fi
		sleep 1
	done

	echo "DynamoDB test container did not become ready at $DYNAMODB_TEST_ENDPOINT" >&2
	exit 1
}

start_dynamodb

echo "=== gofmt ==="
gofmt -l .

echo "=== go vet ==="
go vet -tags=integration ./...

echo "=== unit tests ==="
go test ./tests/unit/...

echo "=== integration tests ==="
go test -tags=integration -p=1 ./tests/integration/...

echo "=== race detector ==="
go test -race -tags=integration -p=1 ./tests/unit/... ./tests/integration/...

echo "=== coverage (project >= 90%) ==="
go test -count=1 -tags=integration -p=1 -coverpkg=./internal/... -coverprofile=coverage-project.out ./tests/unit/... ./tests/integration/...
python3 - <<'PY'
from pathlib import Path

rows = {}
for line in Path("coverage-project.out").read_text().splitlines()[1:]:
    location, statements, count = line.rsplit(" ", 2)
    key = (location, int(statements))
    rows[key] = rows.get(key, False) or int(count) > 0


def coverage(prefix):
    selected = [(statements, covered) for (location, statements), covered in rows.items() if location.startswith(prefix)]
    total = sum(statements for statements, _ in selected)
    covered = sum(statements for statements, covered in selected if covered)
    return covered, total, (covered / total * 100) if total else 0.0


def report(label, prefix):
    covered, total, percent = coverage(prefix)
    print(f"{label}: {percent:.2f}% ({covered}/{total} statements)")
    return percent


project = report("project coverage", "github.com/hbk/hbk-missions-service/internal/")
report("domain coverage", "github.com/hbk/hbk-missions-service/internal/missions/domain/")
report("application coverage", "github.com/hbk/hbk-missions-service/internal/missions/application/")
report("dynamodb coverage", "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb/")
if project < 90.0:
    raise SystemExit("project coverage is below the required 90% or the coverage scope is empty")
PY

echo "=== SDD validation passed ==="
