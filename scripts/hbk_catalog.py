"""Environment-eligible HBK mission catalog collection."""

from seed_catalog import load_catalog
from seed_translations import translated_definitions

HBK_CATALOGS = (
    "hbk-air-pvp-missions.json",
    "hbk-arena-pve-missions.json",
    "hbk-arena-training-missions.json",
    "hbk-bounty-missions.json",
    "hbk-campaigns-missions.json",
    "hbk-fighter-racing-arrow-01-missions.json",
    "hbk-fighter-racing-arrow-02-missions.json",
    "hbk-fighter-racing-gladius-01-missions.json",
    "hbk-fighter-racing-gladius-02-missions.json",
    "hbk-fps-pvp-missions.json",
    "hbk-hauling-missions.json",
    "hbk-mining-missions.json",
    "hbk-racing-consistency-missions.json",
    "hbk-racing-personal-missions.json",
    "hbk-racing-records-missions.json",
    "hbk-racing-specials-missions.json",
    "hbk-salvage-missions.json",
    "hbk-security-pve-missions.json",
)
INTRO_CATALOG = "intro-missions.json"
MAX_CATALOG_MISSIONS = 33


def reject_duplicates(groups):
    seen = {}
    for filename, selected in groups:
        for row in selected:
            code = row["DefinitionCode"]["S"]
            if code in seen:
                raise ValueError(
                    f"Duplicate definition code: {code} in {seen[code]} and {filename}")
            seen[code] = filename
    return groups


def mission_catalogs(root, environment):
    groups = []
    translations = root / "seeds" / "translations"
    for name in HBK_CATALOGS + (INTRO_CATALOG,):
        catalog = load_catalog(root / "seeds" / name)
        if environment not in catalog["environments"]:
            continue
        selected = translated_definitions(catalog, environment, translations)
        if len(selected) > MAX_CATALOG_MISSIONS:
            raise ValueError(f"{name} exceeds {MAX_CATALOG_MISSIONS} missions per transaction")
        groups.append((name, selected))
    if not groups:
        raise ValueError(f"No default mission catalogs enabled for {environment}")
    return reject_duplicates(groups)
