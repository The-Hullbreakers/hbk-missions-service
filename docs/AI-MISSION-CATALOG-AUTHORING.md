# AI Mission Catalog Authoring Guide

This guide is the operating contract for an AI agent that authors HBK mission
catalog content. It is optimized for batch generation of solo and team missions
while preserving the already approved introductory mission.

## Non-negotiable constraints

1. **First Blood is protected.** Do not create, rewrite, rename, reversion,
   translate, or delete:
   - `seeds/intro-missions.json`
   - `seeds/translations/intro-first-contact-v1.en.json`
   - definition code `intro-first-contact`
   - the CI steps named `Synchronize introductory mission`
2. **Use the seed catalog as the canonical batch-authoring path.** Do not write
   DynamoDB items directly and do not use `put-item` for offers.
3. **Spanish is the canonical player-facing source.** English is a reviewed,
   structurally complete translation bound to the exact Spanish snapshot.
4. **Never invent schema fields.** The explicit seed validator rejects missing
   or additional fields.
5. **Never apply remote writes autonomously.** Rendering and local validation are
   allowed. `--apply` against shared infrastructure requires explicit human
   instruction, correct credentials, and `--confirm-remote`.
6. **Removing a mission from a file does not retire it.** Retirement/withdrawal
   is a separate operational decision.
7. **Do not change runtime code, CI, IAM, seasons, contracts, or economics
   infrastructure as part of content generation.** If automatic deployment of a
   new catalog is desired, that is a separate governed change.

## Mental model

A mission is not just text. The seed pipeline creates three related rows per
mission and season:

1. an immutable `DEFINITION` history row: `SK = <DefinitionCode>#<Version>`;
2. the current `DEFINITION` row: `SK = <DefinitionCode>`;
3. one stable `OFFER` row for the active season.

Already accepted contracts keep their frozen terms. Editing a published mission
without incrementing its version is rejected. Downgrades are rejected.

The seed synchronizer is transactional per catalog file. With an active season,
a catalog writes about `3N + 1` transaction operations for `N` missions and the
DynamoDB transaction limit is 100. Keep each catalog at **33 missions or fewer**;
split larger batches into separate explicit catalog files.

## Required input before generation

The AI must ask for or infer these inputs before writing content. If any critical
input is missing, it must ask rather than guess:

```yaml
catalog:
  filename: seeds/<family>-missions.json
  purpose: <short business purpose>
  environments: [staging]        # use production only with explicit approval
  deployment_intent: local-only | manual-staging | pipeline-candidate

mission_batch:
  count: <number>
  modes: [SOLO, TEAM]            # or only one mode
  categories: [<existing category names>]
  theme: <game activity/theme>
  season_or_patch_context: <if relevant>

for_each_mission:
  working_title: <optional human seed idea>
  player_action: <what the player must actually do>
  countable_unit: <kill, delivery, deposit, contract, participant, etc.>
  unit_target: <positive cap, or explicit unlimited>
  merit_budget: <desired approximate total merits>
  completion_reward: <one-time reward when fully approved>
  evidence_standard: <what video must prove>
  uniqueness_rules: <what cannot be repeated or reused>
  team_requirements:
    minimum_participants: <number, if TEAM>
    recommended_participants: <text, if any>
    participation_test: <how reviewers verify real participation>
```

## Exact explicit catalog schema

Create or update a file under `seeds/`. Use **PascalCase exactly**. Do not mix
this seed format with the snake_case admin REST API format.

```json
{
  "environments": ["staging"],
  "missions": [
    {
      "DefinitionCode": "example-live-solo-route",
      "Title": "Título en español",
      "Description": "Descripción Markdown en español.",
      "Category": "HAULING",
      "Mode": "SOLO",
      "CompletionReward": 30,
      "State": "PUBLISHED",
      "Version": "1",
      "Objectives": [
        {
          "ObjectiveID": "entregas-verificadas",
          "Name": "Entregas verificadas",
          "Description": "Cada unidad requiere evidencia de una entrega distinta completada.",
          "Category": "HAULING",
          "MeritPerUnit": 90,
          "Bonus": 0,
          "UnitLimit": 3
        }
      ],
      "Rules": [
        "Solo en el universo persistente PU/LIVE; no cuentan PTU, EPTU ni Arena Commander.",
        "Solo cuentan resultados obtenidos después de aceptar la misión HBK y durante la temporada activa.",
        "El video debe identificar al jugador y mostrar la versión LIVE.",
        "Cada resultado acredita una sola unidad y una sola misión HBK; no se puede reutilizar en otra entrega; revisión manual."
      ]
    }
  ]
}
```

### Mission field rules

| Field | Rule |
| --- | --- |
| `environments` | Top-level list containing `staging`, `production`, or both. Use `["staging"]` unless production content is explicitly approved. This selects catalog eligibility; it is not the write destination. |
| `DefinitionCode` | Stable public identity. Lowercase slug matching `[a-z0-9]+(?:-[a-z0-9]+)*`; unique across all catalogs. Never rename after publication. |
| `Title` | Required nonblank Spanish title. |
| `Description` | Required nonblank Spanish Markdown description. Keep it player-facing and concise. |
| `Category` | Required nonblank category. Reuse an existing category unless a new taxonomy has explicit product approval. Objective categories must exactly match it. |
| `Mode` | Exactly `SOLO`, `TEAM`, or `FLEX`. |
| `CompletionReward` | Nonnegative integer. This is the one-time competitive reward when the contract is fully approved. Use `0` when no extra completion reward is intended. |
| `State` | Always `PUBLISHED` in seed catalogs. |
| `Version` | Positive integer as a string. New missions start at `"1"`. Any change to an already published mission requires incrementing that mission's version. Never reuse or downgrade a version. |
| `Objectives` | Exactly 1–5 objectives. Every objective must use the exact objective schema. |
| `Rules` | Non-empty ordered list of nonblank Spanish rules in seed catalogs. |

### Objective field rules

| Field | Rule |
| --- | --- |
| `ObjectiveID` | Lowercase slug matching `[a-z0-9]+(?:-[a-z0-9]+)*`; unique within the mission. It is a stable identity, not display text. |
| `Name` | Required nonblank Spanish objective name. |
| `Description` | Required reviewer/player-facing explanation of what counts as one unit. |
| `Category` | Must equal the mission `Category`. |
| `MeritPerUnit` | Positive integer. Every objective scores; there is no zero-point objective in the seed schema. |
| `Bonus` | Nonnegative integer. It is added **per confirmed unit**, so use `0` unless per-unit bonus economics are intentional. Use `CompletionReward` for one-time completion rewards. |
| `UnitLimit` | Nonnegative integer. Positive values cap units. `0` means unlimited, but avoid it unless open-ended scoring is intentional because board maximums are calculated from capped units. |

### Existing categories

Current cataloged categories include:

```text
ARENA_COMMANDER
BOUNTY_HUNTING
HAULING
MINING
PVP_AIR
PVP_DUEL
PVP_FPS
RACING
SALVAGE
SECURITY
```

`MEDICAL_RESCUE` and `EXPLORATION` appear as product candidates, but introducing
any new or rarely used category can affect filtering, season configuration,
leaderboards, frontend labels, and player communication. Require explicit human
approval before adding a category not already present in the live catalog family.

## Solo mission design rules

Use `Mode: "SOLO"` when the player executes and evidences the mission alone and
credits belong on the individual track.

A good solo mission must define:

- one observable player action;
- a countable unit with a stable uniqueness concept;
- a finite `UnitLimit` whenever possible;
- exactly what video evidence must show;
- game environment eligibility (`PU/LIVE`, Arena Commander, etc.);
- timing eligibility (after accepting the HBK mission and during the active season);
- exclusions (NPCs, allies, alternate accounts, arranged results, reused evidence).

Solo example patterns:

- `pvp-live-fps-*`: unique human victims, combat evidence, no arranged kills.
- `mining-live-*`: distinct deposits or minerals, scan/fracture/extraction evidence.
- `hauling-live-*`: distinct completed deliveries, mobiGlas completion evidence.
- `arena-live-*`: online Arena Commander result screens, no offline matches.

## Team/group mission design rules

Use `Mode: "TEAM"` when the mission is accepted with a team and credits belong
on the team track. Do not use `TEAM` merely because several players happen to be
present; use it when team identity and team standings are part of the mission.

Important system limitation: the explicit seed schema does **not** encode minimum
or maximum roster size as structured data. Participation requirements are
moderation rules. Encode them clearly in `Objectives[].Description` and `Rules`.
For example: “at least four confirmed team members” and “the moderator must
reject the entire submission if the minimum cannot be verified.”

A good team mission must define:

- the team-level outcome that counts;
- how reviewers identify confirmed roster members;
- what counts as real participation;
- the minimum number of participants, if any;
- whether extra participants create additional units;
- whether rewards are fixed team rewards or scale by verified participation;
- that individual actions do not count unless the team outcome is completed, when applicable;
- a recommended team size as guidance, not as an enforced system constraint.

`FLEX` is not a shortcut for “solo or group.” It means the mission deliberately
supports both tracks and the acceptance flow chooses one track. Use `FLEX` only
when product design explicitly requires that behavior.

## Scoring design rules

For capped objectives, the maximum shown by the board is:

```text
sum((MeritPerUnit + Bonus) * UnitLimit for each objective) + CompletionReward
```

Design scoring backwards from the intended total:

1. choose the intended maximum total merits;
2. choose a one-time `CompletionReward`;
3. distribute the remainder across objective units;
4. verify that `MeritPerUnit` is a positive integer for every objective;
5. keep `Bonus` at `0` unless a per-unit bonus is deliberate;
6. state the intended maximum in the generation notes and verify it after rendering.

Example: three units at 90 each plus 30 completion reward gives
`3 × 90 + 30 = 300` total merits.

For team missions, scoring is still team scoring: credits do not multiply across
members. If more participants should increase the team reward, model that as an
additional objective with explicit units, as in `team-live-tsg-nyx`, and explain
the moderation rule precisely.

## Evidence and rules writing standard

Write rules as moderation-ready requirements, not lore. Every mission should
normally include these elements, adapted to its environment:

```text
Solo en el universo persistente PU/LIVE; no cuentan PTU, EPTU ni Arena Commander.
Solo cuentan resultados obtenidos después de aceptar la misión HBK y durante la temporada activa.
El video debe identificar al jugador y mostrar la versión LIVE.
Cada resultado acredita una sola unidad y una sola misión HBK; no se puede reutilizar en otra entrega; revisión manual.
```

For Arena Commander missions, replace the first rule with the correct online
LIVE simulator boundary, for example:

```text
Exclusivamente en Arena Commander online de LIVE; no cuentan PTU, EPTU, PU ni partidas offline.
```

For team missions, use a team-specific evidence rule:

```text
El video debe mostrar la versión LIVE, identificar a los miembros confirmados que participaron y demostrar su participación real.
```

Do not claim the system automatically verifies telemetry, identity, uniqueness,
video continuity, or reuse. These are manual moderation rules unless the domain
already implements them.

## Translation contract

Every catalog mission selected for rendering must have exactly one translation
record in `seeds/translations/*.json`. The loader scans every JSON file in that
folder. A duplicate `(DefinitionCode, DefinitionVersion)` anywhere is an error.

The translation record has exactly these top-level fields:

```json
{
  "translations": [
    {
      "DefinitionCode": "example-live-solo-route",
      "DefinitionVersion": "1",
      "SourceSpanish": {
        "Title": "Título en español",
        "Description": "Descripción Markdown en español.",
        "Rules": [
          "Regla española 1"
        ],
        "Objectives": [
          {
            "ObjectiveID": "entregas-verificadas",
            "Name": "Entregas verificadas",
            "Description": "Cada unidad requiere evidencia de una entrega distinta completada."
          }
        ]
      },
      "English": {
        "Title": "English title",
        "Description": "English Markdown description.",
        "Rules": [
          "English rule 1"
        ],
        "Objectives": [
          {
            "ObjectiveID": "entregas-verificadas",
            "Name": "Verified deliveries",
            "Description": "Each unit requires evidence of a distinct completed delivery."
          }
        ]
      }
    }
  ]
}
```

Translation rules:

- `SourceSpanish` must exactly equal the current Spanish seed content;
- `English.Rules` must have the same count and order as Spanish rules;
- English objective `ObjectiveID` values must exactly match the Spanish IDs;
- never translate identifiers or reward values;
- reward values are not part of translation records;
- English must be human-quality reviewed text, not placeholder machine output;
- changing Spanish content makes the existing translation stale and requires a
  new version plus a new matching translation record.

File names are conventions, not semantics. Follow the existing pattern:

```text
seeds/translations/<catalog-or-family>-v<version>.en.json
```

## Recommended file organization

Prefer small, deployment-coherent catalog files:

```text
seeds/solo-live-missions.json          # solo PU/LIVE batch, if approved
seeds/team-live-missions.json          # additional team batch, if approved
seeds/<theme>-missions.json            # theme-specific alternative
```

When extending an existing family, prefer the existing file if it has the same
deployment target and ownership:

- `seeds/pvp-missions.json` — production-enabled PvP solo ladder;
- `seeds/competitive-missions.json` — staging-only solo competitive catalog;
- `seeds/team-missions.json` — staging-only team catalog;
- `seeds/racing-missions.json` — generated racing catalog with a different schema;
  do not convert it to the explicit format unless that migration is explicitly requested.

Do not put new content into `seeds/intro-missions.json`.

## Validation workflow for the authoring AI

Run these commands from the repository root. Rendering validates schema,
translation presence, exact Spanish snapshots, and translation structure without
AWS writes.

### 1. Validate JSON syntax

```sh
python3 -m json.tool seeds/<catalog>.json >/dev/null
python3 -m json.tool seeds/translations/<translation>.en.json >/dev/null
```

### 2. Render the staging catalog without writing

```sh
python3 -B scripts/seed_missions.py \
  --catalog seeds/<catalog>.json \
  --environment staging \
  --season-id validation-season \
  --render > /tmp/<catalog>.render.json
```

Expected result for `N` missions: `3N` rendered rows — historical definition,
current definition, and offer for each mission.

### 3. Render production only if production is enabled

If the catalog contains `production` in `environments` and production use is
approved, also run:

```sh
python3 -B scripts/seed_missions.py \
  --catalog seeds/<catalog>.json \
  --environment production \
  --season-id validation-season \
  --render > /tmp/<catalog>.production.render.json
```

If production is not enabled, confirm that the production render fails with
`Catalog is not enabled for this environment`; that is expected for staging-only
catalogs.

### 4. Run seed/catalog tests

```sh
python3 -m unittest discover -s tests/unit/seeds -v
make seed-tests
```

When adding a new catalog family, add a focused test under `tests/unit/seeds/`
following `test_team_mission_catalog.py` or `test_competitive_mission_catalog.py`.
At minimum, the test should render the catalog and assert:

- mission count and unique `DefinitionCode` values;
- expected modes and categories;
- objective counts, unit caps, and total merits;
- bilingual content exists;
- production eligibility or rejection matches the intended deployment scope.

### 5. Inspect the final diff

```sh
git diff --check
git diff -- seeds specs docs tests
```

The AI must report exact commands and actual results. It must not claim local or
remote loading unless those commands were really executed.

## Loading and deployment boundaries

### Local validation/loading

The all-in-one local bootstrap currently loads only racing, PvP, and the
introductory catalog:

```sh
python3 -B scripts/seed_local_missions.py          # validate only
python3 -B scripts/seed_local_missions.py --apply  # write local DynamoDB
```

A newly created catalog is not included in that bootstrap unless the bootstrap
is deliberately changed. For a standalone local catalog load, use the explicit
script against loopback DynamoDB Local:

```sh
AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy \
python3 -B scripts/seed_missions.py \
  --catalog seeds/<catalog>.json \
  --environment staging \
  --table hbk-missions-local \
  --region us-east-1 \
  --endpoint-url http://localhost:8000 \
  --require-active-season \
  --apply
```

### Shared staging/production

Remote writes are operational actions, not authoring actions. The only supported
remote path is `scripts/seed_missions.py --apply` with the correct table, region,
credentials, active season, and `--confirm-remote`.

The deployment pipeline currently synchronizes the racing catalog and First
Blood. Adding a new catalog file does **not** automatically deploy it. Updating
CI/CD to synchronize another catalog is a separate governed infrastructure/content
deployment change and requires explicit approval.

## Runtime admin API interaction, only for approved one-off operations

The repository also exposes admin/moderator runtime endpoints. This is not the
preferred bulk catalog path because the seed catalog is reproducible, reviewed,
versioned, and transactionally synchronized. If a human explicitly requires a
one-off runtime-created mission, the sequence is:

1. `POST /api/v1/missions/definitions` with snake_case Spanish content and an
   optional complete `translations.en` block;
2. `POST /api/v1/missions/definitions/{definition_code}/publish` with the
   selected positive integer version string;
3. `POST /api/v1/missions/offers` with `offer_id`, `definition_code`, and
   optional `definition_version`.

Requirements and cautions:

- caller must be authenticated as `admin` or `moderator`;
- an active season must exist before publishing an offer;
- publishing freezes the bilingual content and economics;
- publication requires structurally complete English for new versions;
- do not use this API as a bulk generation mechanism unless a human explicitly
  approves that operational mode;
- do not hard-code tokens, cookies, or secrets in generated artifacts.

## Copy-paste prompt for the mission-authoring AI

Use this prompt verbatim, replacing only the bracketed inputs:

```text
You are authoring mission catalog content for the hbk-missions-service repository.

Read and follow docs/AI-MISSION-CATALOG-AUTHORING.md as a strict operating contract.
Also read seeds/README.md, scripts/seed_catalog.py, scripts/seed_translations.py,
and at least one existing solo catalog plus seeds/team-missions.json.

Protected content:
- Never modify seeds/intro-missions.json.
- Never modify seeds/translations/intro-first-contact-v1.en.json.
- Never reuse or alter DefinitionCode intro-first-contact.
- First Blood / Primera sangre is already maintained manually and is outside your scope.

Task:
Create [NUMBER] missions for [THEME/ACTIVITY], split as [N_SOLO] SOLO and [N_TEAM] TEAM missions.
Use categories only from this approved list: [APPROVED_CATEGORIES].
Target catalog file: seeds/[CATALOG_FILE].json.
Target translation file: seeds/translations/[TRANSLATION_FILE].en.json.
Target environments: [staging] unless I explicitly approve production here: [PRODUCTION_APPROVAL_OR_NONE].
Deployment intent: [local-only/manual-staging/pipeline-candidate].

Mandatory output:
1. Valid explicit catalog JSON using exact PascalCase fields.
2. Valid source-bound English translation JSON.
3. No comments, trailing commas, extra fields, missing fields, or placeholder text.
4. Spanish is canonical and player-facing; English is reviewed-quality and structurally complete.
5. Every mission has 1-5 objectives, exact objective fields, unique slug ObjectiveIDs, and rules suitable for manual video moderation.
6. TEAM missions must encode roster/participation requirements in objectives and rules because the schema does not enforce team size.
7. Keep Bonus at 0 unless I explicitly request per-unit bonus economics.
8. Prefer finite positive UnitLimit values. Do not use unlimited UnitLimit 0 without explicit approval.
9. Calculate and report max merits as sum((MeritPerUnit + Bonus) * UnitLimit) + CompletionReward for every mission.
10. Do not edit runtime code, CI/CD, AWS infrastructure, seeds/intro-missions.json, contracts, seasons, or existing approved translations outside this batch.
11. Do not run --apply and do not write to remote AWS. Render-only validation is allowed.

Before writing, ask me for any missing values needed to determine action, countable unit, unit target, merit budget, completion reward, evidence standard, team minimum participation, and deployment intent.

After writing, run from the repository root:
- python3 -m json.tool seeds/[CATALOG_FILE].json >/dev/null
- python3 -m json.tool seeds/translations/[TRANSLATION_FILE].en.json >/dev/null
- python3 -B scripts/seed_missions.py --catalog seeds/[CATALOG_FILE].json --environment staging --season-id validation-season --render > /tmp/[CATALOG_FILE].render.json
- python3 -m unittest discover -s tests/unit/seeds -v
- make seed-tests
- git diff --check

Return:
- files changed;
- per-mission mode/category/unit cap/max merits;
- exact validation commands and pass/fail output summary;
- unresolved assumptions or questions;
- confirmation that First Blood files were not modified.
```

## Human review checklist

Before accepting generated content, review these points manually:

- The mission is fun, legible, and achievable in the current Star Citizen patch.
- The action cannot be trivially farmed with alts, allies, arranged victims, or reused clips.
- Evidence requirements are precise enough for two moderators to reach the same verdict.
- Team missions do not accidentally multiply team points across members.
- Merit totals fit the intended season economy.
- Production enablement is intentional.
- First Blood is untouched.
- New catalog deployment intent is explicit: local-only, manual staging, or a separately governed pipeline change.
