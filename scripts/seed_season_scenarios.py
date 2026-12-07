#!/usr/bin/env python3
"""Load off-season, fresh-start or mid-season previews locally or on a guarded remote table."""

import argparse
from collections import Counter
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
import sys

from hbk_catalog import mission_catalogs
from seed_aws import AWS
from season_scenario_calendar import plan_mid_season_load
from season_scenario_local import (active_users, converge_rows, create_preview_table,
                                   scan_rows, table_exists, update_mid_season_calendar,
                                   validate_schema)
from season_scenario_model import (PROFILES, active_season_conflict, build_scenario,
                                   plan_load, validate_target)

ROOT = Path(__file__).resolve().parents[1]


def catalog_definitions(root):
    return [row for _, rows in mission_catalogs(root, "staging") for row in rows]


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--scenario", choices=PROFILES, required=True)
    parser.add_argument("--table",
                        help="destination table; default hbk-missions-preview-<scenario> on loopback")
    parser.add_argument("--users-table", default="hbk-users",
                        help="table read for the mid-season roster (default hbk-users)")
    parser.add_argument("--users-remote", action="store_true",
                        help="read --users-table from ambient AWS instead of the destination endpoint")
    parser.add_argument("--users-region",
                        help="region for --users-table; default: --region")
    parser.add_argument("--region", default="us-east-1")
    parser.add_argument("--endpoint-url",
                        help="DynamoDB endpoint; omit with --table to use ambient AWS")
    parser.add_argument("--users",
                        help="comma-separated active usernames forming the roster; "
                             "default: every active member of --users-table")
    parser.add_argument("--apply", action="store_true",
                        help="Delete stale preview-owned rows, insert missing rows and "
                             "apply the guarded mid-season calendar; otherwise preview only")
    parser.add_argument("--confirm-remote", action="store_true",
                        help="Required for --apply when the destination is ambient AWS")
    args = parser.parse_args(argv)
    if not re.fullmatch(r"hbk-users(-[a-z0-9-]+)?", args.users_table):
        parser.error("--users-table must name an hbk-users* table")

    endpoint = args.endpoint_url
    if endpoint is None and args.table is None:
        endpoint = "http://localhost:8000"
    remote = endpoint is None
    if remote and args.apply and not args.confirm_remote:
        parser.error("--apply on a remote destination requires --confirm-remote")
    table = validate_target(endpoint, args.scenario, args.table)
    if table is None:
        parser.error("Only fixed preview tables on HTTP loopback, or an explicit "
                     "--table destination, are allowed")
    users_endpoint = None if args.users_remote else endpoint
    users_region = args.users_region or args.region
    users_env = dict(os.environ) if args.users_remote else None
    if users_env is not None:
        for var in ("AWS_ENDPOINT_URL", "AWS_ENDPOINT_URL_DYNAMODB"):
            users_env.pop(var, None)
    if not remote:
        os.environ.update(AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="test",
                          AWS_EC2_METADATA_DISABLED="true", AWS_DEFAULT_REGION="us-east-1")
        os.environ.pop("AWS_SESSION_TOKEN", None)
        os.environ.pop("AWS_PROFILE", None)

    users_aws = AWS(args.users_table, users_region, users_endpoint, env=users_env)

    def roster():
        if args.scenario != "mid-season":
            return []
        actives = active_users(users_aws)
        if args.users is None:
            return actives
        wanted = sorted({user.strip() for user in args.users.split(",") if user.strip()})
        if not set(wanted).issubset(actives):
            raise ValueError("--users contains usernames that are not active in the users table")
        return wanted

    definitions = catalog_definitions(ROOT)
    usernames = roster()
    desired = build_scenario(args.scenario, definitions, usernames)
    if desired is None:
        raise ValueError("Scenario requires valid catalog and at least one member")
    destination = AWS(table, args.region, endpoint)
    exists = table_exists(destination)
    if exists:
        validate_schema(destination)
    existing = scan_rows(destination) if exists else []
    calendar = None
    if args.scenario == "mid-season":
        desired, pending, stale, calendar = plan_mid_season_load(
            existing, desired, datetime.now(timezone.utc))
    else:
        plan = plan_load(existing, desired)
        if plan is None:
            raise ValueError("Preview contains unexpected or divergent rows; no changes applied")
        pending, stale = plan
    if args.apply:
        if active_season_conflict(existing, desired):
            raise ValueError("Destination already has a different ACTIVE season; "
                             "refusing to create a second active season")
        if not exists:
            if remote:
                raise ValueError("Remote destination table does not exist; never created")
            if not table.startswith("hbk-missions-preview-"):
                raise ValueError("Local destination table does not exist; "
                                 "only hbk-missions-preview-* tables are created")
            create_preview_table(destination)
        # An identity change during a load must fail before the first write.
        if args.scenario == "mid-season" and usernames != roster():
            raise ValueError("Active members changed during preview generation")
        converge_rows(destination, pending, stale)
        if calendar is not None:
            update_mid_season_calendar(destination, calendar, allowed_table=table)
        verify = plan_load(scan_rows(destination), desired)
        if verify is None or verify != ([], []):
            raise RuntimeError("Preview verification failed")
    counts = dict(sorted(Counter(row["PK"]["S"] for row in desired).items()))
    report = {"scenario": args.scenario, "table": table, "applied": args.apply,
              "counts": counts, "pending": len(pending), "stale": len(stale)}
    if args.scenario == "mid-season":
        report["calendar_pending"] = calendar is not None and not args.apply
    print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, RuntimeError, OSError, KeyError, IndexError, TypeError,
            StopIteration) as error:
        print("Preview rejected; check destination, roster, schema, or conflicting "
              f"rows ({error})", file=sys.stderr)
        sys.exit(1)
