"""Plan the calendar for the fixed local mid-season fixture."""
from datetime import datetime, timedelta, timezone
from typing import NamedTuple

from seed_values import av, key
from season_scenario_model import plan_load

MID_SEASON_ID = 'preview-mid-season'
MID_SEASON_TABLE = 'hbk-missions-preview-mid-season'
LEGACY_SCHEDULE = {
    'ScheduleActiveDays': av(21), 'ScheduleOffDays': av(7),
    'ScheduleSeriesPrefix': av(MID_SEASON_ID), 'ScheduleSeriesIteration': av(0),
}
CALENDAR_FIELDS = ('StartsAt', 'PreviewEndsAt', *LEGACY_SCHEDULE,
                   'ScheduleActiveWeeks', 'ScheduleOffWeeks')


class CalendarUpdate(NamedTuple):
    before: dict
    after: dict


def preview_calendar(start):
    fmt = '%Y-%m-%dT%H:%M:%SZ'
    parsed = datetime.strptime(start, fmt)
    if parsed.strftime(fmt) != start:
        raise ValueError('Preview has an invalid calendar start')
    return {'StartsAt': av(start), 'PreviewEndsAt': av((parsed + timedelta(days=21)).strftime(fmt))}


def plan_mid_season_load(existing, desired, now):
    season_key = key('SEASON', MID_SEASON_ID)
    def is_season(row):
        return all(row.get(field) == value for field, value in season_key.items())

    base = next((row for row in desired if is_season(row)), None)
    if base is None:
        raise ValueError('Preview plan is missing its season row')
    saved = next((row for row in existing if is_season(row)), None)
    if saved is None or saved == base:
        start = (now.astimezone(timezone.utc) - timedelta(days=10)).date().isoformat() + 'T00:00:00Z'
    else:
        start = saved.get('StartsAt', {}).get('S', '')
    scheduled = {**base, **preview_calendar(start)}
    legacy = {**base, 'StartsAt': av(start), **LEGACY_SCHEDULE}
    if saved is not None and saved not in (base, legacy, scheduled):
        raise ValueError('Preview contains unexpected or divergent rows; no changes applied')

    update = None if saved == scheduled else CalendarUpdate(saved or base, scheduled)
    planned = [scheduled if is_season(row) else row for row in desired]
    compared = [scheduled if update and row == update.before else row for row in existing]
    # Insert only a bare season until every missing row is in place.
    plan = plan_load(compared, desired if saved is None else planned)
    if plan is None:
        raise ValueError('Preview contains unexpected or divergent rows; no changes applied')
    pending, stale = plan
    return planned, pending, stale, update
