---
change_id: BUG-0066
status: archived
---

## MODIFIED REQ-SCC-019

The fixed local mid-season fixture keeps its existing ID and dependent records.
It starts near the midpoint of a 21-day competition window modeled with a
7-day break. It is not recurring: the scheduler does not transition it or
create a successor. Season reads expose a UTC `preview_ends_at` for this
fixture, with `starts_at` and without a recurring `schedule`.

Explicit apply finishes missing-row insertion before setting the calendar.
It preserves a previously set start, including during migration of the
exact prior synthetic series. Dry runs do not write; conflicting rows
still fail closed. Other previews and schedules are unchanged.
