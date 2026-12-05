"""Exact legacy mission codes eligible for the CHG-0077 cleanup."""

_RACING_TRACKS = ("snake-pit", "yadar-valley", "the-icebreaker")
_RACING_SHIPS = ("arrow", "gladius")
_RACING_LEVELS = ("cadete", "piloto", "veterano", "as")

RETIRED_MISSION_CODES = frozenset(
    {f"racing-{track}-{ship}-{level}"
     for track in _RACING_TRACKS for ship in _RACING_SHIPS for level in _RACING_LEVELS}
    | {f"pvp-live-fps-{count}" for count in (5, 10, 20, 50)}
    | {f"pvp-live-air-{count}" for count in (5, 10, 20, 50)}
    | {f"pvp-live-duel-{count}" for count in (1, 3, 5, 10)}
    | {
        "mining-live-first-strike",
        "mining-live-ore-sampler",
        "arena-live-pirate-swarm",
        "arena-live-duel",
        "salvage-live-hull-to-hull",
        "hauling-live-service-route",
        "team-live-tsg-nyx",
        "team-live-bounty-hrt",
        "team-live-bounty-vhrt-ert",
        "team-live-mining",
        "team-live-salvage",
        "team-live-hauling",
    }
)
