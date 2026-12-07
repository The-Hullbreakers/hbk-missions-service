"""Deterministic, provider-free season preview model and safety guards."""

import re
from urllib.parse import urlsplit

from seed_values import av, key, offer_item, versioned
from season_scenario_contracts import contract_for
from season_scenario_credits import credits_for

PROFILES = ("off-season", "fresh-start", "mid-season")
PREVIEW_OWNED_PKS = ("CONTRACT", "MERIT_CREDIT")
# Allowlist, not denylist: unknown table names fail closed until admitted.
TABLE_NAME = re.compile(r"hbk-missions-(?:stg|preview-[a-z0-9-]+)")
LOCAL_TABLE_NAMES = frozenset({"hbk-missions-local"})


def _allowed_table(name, remote):
    if remote:
        return bool(TABLE_NAME.fullmatch(name))
    return bool(TABLE_NAME.fullmatch(name)) or name in LOCAL_TABLE_NAMES


def validate_target(endpoint, scenario, table=None):
    if scenario not in PROFILES:
        return None
    if endpoint is None:
        # Ambient AWS destination; the caller enforces --confirm-remote.
        return table if table and _allowed_table(table, remote=True) else None
    try:
        url = urlsplit(endpoint)
        port = url.port
    except ValueError:
        return None
    if (url.scheme != "http" or url.hostname not in ("localhost", "127.0.0.1", "::1")
            or port is None or url.username is not None or url.password is not None or url.path or url.query or url.fragment):
        return None
    name = table or f"hbk-missions-preview-{scenario}"
    return name if _allowed_table(name, remote=False) else None


def is_preview_owned(row):
    pk = row.get("PK", {}).get("S")
    sk = row.get("SK", {}).get("S", "")
    return pk in PREVIEW_OWNED_PKS and sk.startswith("preview-contract-")


def plan_load(existing, desired):
    """(pending inserts, stale preview-owned deletes), or None on divergence."""
    wanted = {}
    for row in desired:
        identity = (row["PK"]["S"], row["SK"]["S"])
        if identity in wanted:
            return None
        wanted[identity] = row
    found, stale = {}, []
    for row in existing:
        identity = (row["PK"]["S"], row["SK"]["S"])
        if identity in found:
            return None
        desired_row = wanted.get(identity)
        if desired_row is None or desired_row != row:
            # Foreign rows (real contracts, read models, acknowledgements) are
            # tolerated and never touched; only preview-owned rows converge.
            if is_preview_owned(row):
                stale.append(row)
            elif desired_row is not None:
                return None
            continue
        found[identity] = row
    pending = [row for identity, row in wanted.items() if identity not in found]
    return pending, stale


def active_season_conflict(existing, desired):
    """True when the load would activate a season beside a different ACTIVE one."""
    def is_active_season(row):
        return (row.get("PK", {}).get("S") == "SEASON"
                and row.get("State", {}).get("S") == "ACTIVE")
    wanted = {row["SK"]["S"] for row in desired if is_active_season(row)}
    return bool(wanted) and any(
        is_active_season(row) and row["SK"]["S"] not in wanted for row in existing)


def build_scenario(scenario, definitions, usernames):
    if scenario not in PROFILES or not definitions:
        return None
    selected = sorted(definitions, key=lambda row: row["DefinitionCode"]["S"])
    rows = [row for definition in selected for row in (definition, versioned(definition))]
    if scenario == "off-season":
        return rows
    season_id = f"preview-{scenario}"
    rows.append({**key("SEASON", season_id), "State": av("ACTIVE"), "Official": {"BOOL": False}})
    offers = [offer_item(definition, season_id) for definition in selected]
    rows.extend(offers)
    if scenario == "fresh-start":
        return rows
    users = sorted(set(usernames))
    if len(users) < 1 or any(not user or "~" in user for user in users):
        return None
    representatives = {}
    for offer in offers:
        representatives.setdefault(offer["Category"]["S"], offer)
    choices = [representatives[category] for category in sorted(representatives)]
    for index, user in enumerate(users[:12]):
        contract = contract_for(choices[index % len(choices)], user, index)
        rows.append(contract)
        rows.extend(credits_for(contract))
    return rows
