"""Plan the calendar for the fixed local mid-season fixture."""
from datetime import datetime, timedelta, timezone

from seed_values import av, key
from season_scenario_model import missing_items

MID_SEASON_ID = 'preview-mid-season'
MID_SEASON_TABLE = 'hbk-missions-preview-mid-season'
CALENDAR_DURATIONS = {
    'ScheduleActiveDays': av(21), 'ScheduleOffDays': av(7),
    'ScheduleSeriesPrefix': av(MID_SEASON_ID), 'ScheduleSeriesIteration': av(0),
}
CALENDAR_FIELDS = ('StartsAt', *CALENDAR_DURATIONS, 'ScheduleActiveWeeks', 'ScheduleOffWeeks')


def plan_mid_season_load(existing, desired, now):
    season_key = key('SEASON', MID_SEASON_ID)
    def is_season(row):
        return all(row.get(field) == value for field, value in season_key.items())

    base = next(row for row in desired if is_season(row))
    saved = next((row for row in existing if is_season(row)), None)
    upgrade = saved == base
    if saved is None or upgrade:
        start = (now.astimezone(timezone.utc) - timedelta(days=10)).date().isoformat() + 'T00:00:00Z'
    else:
        start = saved.get('StartsAt', {}).get('S', '')
        try:
            datetime.strptime(start, '%Y-%m-%dT%H:%M:%SZ')
        except ValueError:
            raise ValueError('Preview has an invalid calendar start')
    calendar = {'StartsAt': av(start), **CALENDAR_DURATIONS}
    scheduled = {**base, **calendar}
    planned = [scheduled if is_season(row) else row for row in desired]
    compared = [scheduled if upgrade and row == base else row for row in existing]
    pending = missing_items(compared, planned)
    if pending is None:
        raise ValueError('Preview contains unexpected or divergent rows; no changes applied')
    return planned, pending, calendar if upgrade else None
