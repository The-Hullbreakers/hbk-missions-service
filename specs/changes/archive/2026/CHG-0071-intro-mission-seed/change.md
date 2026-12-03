---
change_id: CHG-0071-intro-mission-seed
status: archived
validation_status: passed
final_human_approval: approved
risk: L1
canonical_action: none
execution_mode: sequential
created_at: 2026-12-02
updated_at: 2026-12-02
change_path: specs/changes/archive/2026/CHG-0071-intro-mission-seed/
archive_path: specs/changes/archive/2026/CHG-0071-intro-mission-seed/
verified_at: 2026-12-02
reviewer: user
---

# CHG-0071 — Introductory mission seed catalog

## Why

The approved interactive tutorial (hbk-web-app CHG-202) walks a new
player through accepting and starting a real contract. To make that
first step safe and quick, the catalog gains one easy introductory
mission — a single verified takedown — offered in both staging and
production through the existing seed pipeline.

## Approval

Approved in plan form by the user ("approved") on 2026-12-02:
the tutorial plan explicitly includes "una misión introductoria fácil
como matar 1 enemigo en la base de datos". The web plan is recorded in
CHG-202; this dossier covers only the catalog data.

## Scope

- `seeds/intro-missions.json` — explicit-format catalog, one SOLO
  PVP_FPS mission `intro-first-contact` ("Primera sangre"), one
  objective with `UnitLimit: 1`, low merits, `Version: "1"`,
  `State: PUBLISHED`, `environments: ["staging", "production"]`.
- `seeds/translations/intro-first-contact-v1.en.json` — required
  English `ContentEn` source record (Spanish↔English parity enforced
  by `seed_translations.py`).
- `scripts/seed_local_missions.py` — add `intro-missions.json` to the
  local catalog tuple so local seeding produces the intro offer.
- `tests/seeds/test_seed_missions.py` — catalog contract test for the
  intro mission.

## Non-goals

- No backend/runtime changes; the seed pipeline and offer generation
  are unchanged.
- No capacity or once-per-user restriction on the offer itself — the
  once-per-user behavior belongs to the tutorial acknowledgement.
- No canonical spec change (data/catalog only; risk L1).

## Rollout

Operators apply the catalog per season with the existing seed commands
(`scripts/seed_missions.py --catalog seeds/intro-missions.json`). Until
applied, the tutorial's intro-offer step falls back to the first board
offer.

## Outcome

```yaml
status: archived
canonical_paths: []
archive_path: specs/changes/archive/2026/CHG-0071-intro-mission-seed/
verified_at: 2026-12-02
validation_status: passed
reviewer: user
context_scope: none
context_reason: catalog data change; the seed contract tests are the durable evidence
residual_risk: the intro offer does not exist in staging/production until operators apply the catalog with seed_missions.py per season
```
