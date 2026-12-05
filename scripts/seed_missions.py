#!/usr/bin/env python3
"""Render or atomically synchronize versioned mission catalogs using AWS CLI v2."""

import argparse
import json
import os
from pathlib import Path
import subprocess
import sys
from urllib.parse import urlparse

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(Path(__file__).resolve().parent))

from hbk_catalog import mission_catalogs
from seed_actions import definition_actions, offer_action
from seed_aws import AWS
from seed_catalog import definitions, explicit_definitions, load_catalog, positive, rule_list
from seed_sync import plan_synchronization, synchronize
from seed_translations import translated_definitions
from seed_values import av, item, key, offer_item, render, unchanged, versioned


LOOPBACK_HOSTS = ("localhost", "127.0.0.1", "::1")


def is_remote_target(endpoint):
    if not endpoint:
        return True
    try:
        url = urlparse(endpoint)
        url.port
    except ValueError:
        return True
    if url.scheme not in ("http", "https"):
        return True
    return url.hostname not in LOOPBACK_HOSTS


def remote_guard_error(apply, confirm_remote, endpoint):
    if apply and not confirm_remote and is_remote_target(endpoint):
        destination = endpoint or "the ambient AWS endpoint (no --endpoint-url)"
        return (f"--apply targets {destination}, not loopback DynamoDB Local; "
                "pass --confirm-remote to write to a remote table intentionally")
    return None


def collection_result(results, apply):
    season_ids = {result["season_id"] for result in results}
    season = season_ids.pop() if len(season_ids) == 1 else None
    status_values = {result["status"] for result in results}
    return {
        "applied": apply,
        "table": results[0]["table"],
        "season_id": season,
        "definitions": sum(result["definitions"] for result in results),
        "offers": sum(result["offers"] for result in results),
        "status": status_values.pop() if len(status_values) == 1 else "mixed",
        "catalogs": results,
    }


def synchronize_collection(aws, groups, apply, require_active):
    # Validate every remote plan before the first write; each file remains one transaction.
    planned = []
    for name, selected in groups:
        result, actions = plan_synchronization(aws, selected, require_active)
        result["catalog"] = name
        planned.append((result, actions))
    if len({result["season_id"] for result, _ in planned}) != 1:
        raise ValueError("Active season changed during collection validation; no catalog writes performed")
    if not apply:
        return collection_result([result for result, _ in planned], False)
    results = []
    for (result, actions), (name, _) in zip(planned, groups):
        try:
            aws.call("transact-write-items", {"TransactItems": actions})
        except RuntimeError as error:
            raise RuntimeError(
                f"{name} failed during apply; prior catalogs may be applied: {error}") from error
        result["applied"] = True
        results.append(result)
    return collection_result(results, True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--catalog", type=Path,
                        help="explicit single catalog; default is the environment-eligible HBK collection")
    parser.add_argument("--environment", choices=("staging", "production"), required=True)
    parser.add_argument("--table")
    parser.add_argument("--region", default=os.getenv("AWS_DEFAULT_REGION", "us-east-2"))
    parser.add_argument("--endpoint-url")
    parser.add_argument("--season-id", help="For offline rendering only; apply discovers the active season")
    parser.add_argument("--require-active-season", action="store_true")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--render", action="store_true", help="Print AWS attribute-value JSON, without AWS calls")
    mode.add_argument("--dry-run", action="store_true", help="Read and validate remote state; do not write")
    mode.add_argument("--apply", action="store_true")
    parser.add_argument("--confirm-remote", action="store_true",
                        help="Confirm that --apply intentionally writes to a remote (non-loopback) table")
    args = parser.parse_args()
    guard_error = remote_guard_error(args.apply, args.confirm_remote, args.endpoint_url)
    if guard_error:
        parser.error(guard_error)
    if args.catalog:
        groups = [(args.catalog.name, translated_definitions(
            load_catalog(args.catalog), args.environment, ROOT / "seeds/translations"))]
    else:
        groups = mission_catalogs(ROOT, args.environment)
    if args.render:
        if not args.season_id:
            parser.error("--render requires --season-id")
        selected = [row for _, rows in groups for row in rows]
        output = {"items": render(selected, args.season_id)}
    else:
        if not args.table or args.season_id:
            parser.error("--apply/--dry-run require --table and discover season automatically")
        aws = AWS(args.table, args.region, args.endpoint_url)
        if args.catalog:
            output = synchronize(aws, groups[0][1], args.apply, args.require_active_season)
        else:
            output = synchronize_collection(aws, groups, args.apply, args.require_active_season)
        if output["season_id"] is None:
            print("WARNING: No active season. Offers remain pending; rerun after activating a season.", file=sys.stderr)
    print(json.dumps(output, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, RuntimeError, OSError, subprocess.TimeoutExpired) as error:
        print(f"Seed failed: {error}", file=sys.stderr)
        sys.exit(1)
