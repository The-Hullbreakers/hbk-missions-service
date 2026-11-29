#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
endpoint="${1:?expected an isolated DynamoDB Local endpoint}"
[[ "$endpoint" =~ ^http://127\.0\.0\.1:[0-9]{1,5}$ ]] || { echo 'Expected an HTTP loopback endpoint' >&2; exit 2; }
unset AWS_PROFILE AWS_DEFAULT_PROFILE AWS_SESSION_TOKEN AWS_SECURITY_TOKEN
export AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy AWS_DEFAULT_REGION=us-east-1 AWS_REGION=us-east-1
export AWS_EC2_METADATA_DISABLED=true AWS_PAGER=''

aws --endpoint-url "$endpoint" dynamodb create-table --table-name hbk-users \
  --key-schema AttributeName=PK,KeyType=HASH AttributeName=SK,KeyType=RANGE \
  --attribute-definitions AttributeName=PK,AttributeType=S AttributeName=SK,AttributeType=S \
  --billing-mode PAY_PER_REQUEST >/dev/null
aws --endpoint-url "$endpoint" dynamodb wait table-exists --table-name hbk-users
for id in preview-test-1 preview-test-2 preview-test-3; do
  aws --endpoint-url "$endpoint" dynamodb put-item --table-name hbk-users \
    --item "{\"PK\":{\"S\":\"USER#$id\"},\"SK\":{\"S\":\"METADATA#$id\"},\"Status\":{\"S\":\"active\"}}"
done
python3 -B scripts/seed_season_scenarios.py --scenario mid-season --endpoint-url "$endpoint" --apply
output=$(mktemp)
trap 'rm -f "$output"' EXIT
PREVIEW_TEST_DYNAMODB_ENDPOINT="$endpoint" go test -v -tags=integration ./tests/integration/http \
  -run '^TestMidSeasonPreviewCalendar$' -count=1 | tee "$output"
grep -q '^--- PASS: TestMidSeasonPreviewCalendar (' "$output" || { echo 'Mid-season calendar regression did not pass' >&2; exit 1; }
