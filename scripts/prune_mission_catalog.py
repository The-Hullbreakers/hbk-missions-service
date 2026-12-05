#!/usr/bin/env python3
"""Report or delete exact retired legacy mission DEFINITION/OFFER rows safely."""

import argparse
import json
import os
import subprocess
import sys

from hbk_catalog import mission_catalogs
from retired_mission_codes import RETIRED_MISSION_CODES
from seed_aws import AWS
from seed_missions import ROOT, remote_guard_error


def stale_rows(rows, keep):
    stale, skipped = [], []
    for row in rows:
        code = row.get("DefinitionCode", {}).get("S")
        if code in keep:
            continue
        if code in RETIRED_MISSION_CODES:
            stale.append(row)
        else:
            skipped.append(row)
    return stale, skipped


def delete_batches(table, rows, size=100):
    batches = []
    for offset in range(0, len(rows), size):
        actions = []
        for row in rows[offset:offset + size]:
            actions.append({"Delete": {
                "TableName": table,
                "Key": {field: row[field] for field in ("PK", "SK")},
                "ConditionExpression": "#code = :code",
                "ExpressionAttributeNames": {"#code": "DefinitionCode"},
                "ExpressionAttributeValues": {":code": row["DefinitionCode"]},
            }})
        batches.append(actions)
    return batches


def catalog_codes(environment):
    return {
        row["DefinitionCode"]["S"]
        for _, selected in mission_catalogs(ROOT, environment)
        for row in selected
    }


def scan_stale(aws, keep):
    rows = aws.partition("DEFINITION") + aws.partition("OFFER")
    return stale_rows(rows, keep)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--environment", choices=("staging", "production"), required=True)
    parser.add_argument("--table", required=True)
    parser.add_argument("--region", default=os.getenv("AWS_DEFAULT_REGION", "us-east-2"))
    parser.add_argument("--endpoint-url")
    parser.add_argument("--apply", action="store_true", help="delete reviewed stale rows; default is dry-run")
    parser.add_argument("--confirm-remote", action="store_true",
                        help="confirm intentional remote --apply outside loopback DynamoDB Local")
    args = parser.parse_args()
    guard_error = remote_guard_error(args.apply, args.confirm_remote, args.endpoint_url)
    if guard_error:
        parser.error(guard_error)
    aws = AWS(args.table, args.region, args.endpoint_url)
    keep = catalog_codes(args.environment)
    stale, skipped = scan_stale(aws, keep)
    result = {
        "applied": args.apply,
        "table": args.table,
        "kept_definitions": len(keep),
        "stale": len(stale),
        "skipped_unknown": len(skipped),
        "stale_keys": [{"PK": row["PK"]["S"], "SK": row["SK"]["S"]} for row in stale],
        "skipped_keys": [{"PK": row["PK"]["S"], "SK": row["SK"].get("S", "")} for row in skipped],
        "deleted": 0,
    }
    if args.apply and stale:
        for batch in delete_batches(args.table, stale):
            try:
                aws.call("transact-write-items", {"TransactItems": batch})
            except RuntimeError as error:
                raise RuntimeError(
                    "Prune apply failed; prior delete batches may have been applied: "
                    f"{error}") from error
        remaining, _ = scan_stale(aws, keep)
        if remaining:
            raise RuntimeError(f"Prune verification failed: {len(remaining)} stale rows remain")
        result["deleted"] = len(stale)
    print(json.dumps(result, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, RuntimeError, OSError, subprocess.TimeoutExpired) as error:
        print(f"Mission catalog prune failed: {error}", file=sys.stderr)
        sys.exit(1)
