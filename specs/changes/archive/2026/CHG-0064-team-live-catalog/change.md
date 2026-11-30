---
change_id: CHG-0064
title: Add the bilingual TEAM LIVE catalog
status: archived
risk: L1
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/mission-board/spec.md
execution_mode: sequential
validation_status: passed
verified_at: 2026-11-28
source_revision: reviewed working-tree catalog diff based on 6cda409
archive_path: specs/changes/archive/2026/CHG-0064-team-live-catalog/
context_scope: none
---

# Bilingual TEAM LIVE catalog

User-approved L1 catalog change: six TEAM missions for the Star Citizen
PU/LIVE catalog `seeds/team-missions.json` plus its English manifest
`seeds/translations/team-missions-v1.en.json` and docs `seeds/team-missions.md`.
Approved economics: TSG base 1100 with 4 distinct verified participating roster
members, +100 per additional verified member, team total capped at 1400 (7+);
other missions pay per verified unit plus a completion reward. No API,
deployed-service Go, domain, UI, CI, IaC, seed-script, default-bootstrap, or
other-catalog changes; no live reads/writes or deploy. During recovery review,
the local-only translation backfill was scoped to its explicit legacy racing/PvP
manifest set so the TEAM sidecar cannot break that offline utility; this does
not change Lambda behavior or seed rendering. The seed backend supports up to
five flat objectives and no optional-phase metadata: TSG uses exactly two flat
objectives with `CompletionReward: 0`; bonus eligibility and the four-member
roster minimum are manual moderation rules declared in `Rules`, not enforced by
the backend. Partial-evidence review already credits the base with no bonus
units; moderators reject any duplicate or ineligible bonus unit even when the
base is valid. Reuses REQ-MB-001/013/015/017 and REQ-MCF-001/025; no canonical
behavior changes.

## Final review

The requester approved archiving the original content-only L1 catalog scope on
2026-11-28. The local-only backfill compatibility guard was added during
recovery review and is separately evidenced below for final PR review. The
canonical capability is unchanged; the spec index records the archive only.
No AI context snapshot is needed: the seed command and moderation rules are
documented in `seeds/team-missions.md`.

## Acceptance

- `US-0064-001` — Run a Star Citizen activity together.
- `REQ-0064-001` — Offer six bilingual TEAM missions for local verification.
- `SCN-0064-001` — Review six bilingual team offers in a test season. Given
  six supported activities, when rendered for a local test season, then six
  TEAM offers are present with Spanish/English content and the specified
  merits.
- `SCN-0064-002` — Reward the verified TSG roster up to seven. Given a
  completed TSG with four verified members, when the moderator validates it,
  then the base is worth 1100, with 100 more per eligible member up to 1400; a
  three-person or incomplete run is rejected as a manual rule only. Tests check
  declared terms, not moderator or Go behavior.
- `SCN-0064-003` — Refuse production catalog selection. Given production
  selection, when this catalog is rendered, then the seed rejects it.
- `SCN-0064-004` — Preserve the legacy local translation backfill. Given the
  TEAM sidecar in the shared translations directory, when the offline backfill
  loads reviewed translations, then it selects exactly the original racing/PvP
  manifest set and ignores TEAM records.

## Layer gates / verification

Domain and application: not_affected. `depends_on_test_layer: none`.
Gate 3-BOUNDARY (content CLI) was passed before writing catalog data: the test
`python3 -B -m unittest discover -s tests/unit/seeds -p
test_team_mission_catalog.py -v` failed RED with 3 failures, all
`Seed failed: [Errno 2] No such file or directory: '.../seeds/team-missions.json'`
— the missing catalog input, not tooling. After writing data only, the same
command passed (`Ran 3 tests … OK`), and the scoped suite
`python3 -B -m unittest discover -s tests/unit/seeds -v` passed all 36 tests.

Test-to-acceptance mapping:

- TEST-0064-001 → SCN-0064-001/REQ-0064-001: staging render yields 18 items —
  six distinct codes × (versioned definition, current definition, offer),
  `SeasonID=test-season` on offers, Mode TEAM, identical English across the
  three rows, distinct-Spanish titles, exact categories, objectives
  (ID/per-unit/bonus/cap), completion rewards, and team maximums — for
  `seeds/team-missions.json` + `seeds/translations/team-missions-v1.en.json`.
- TEST-0064-002 → SCN-0064-002: TSG offer scores `[1100,1200,1300,1400,1400]`
  for rosters 4–8 (`base + min(players-4, cap) * increment`); ES/EN rules
  declare the four-member minimum and full-submission rejection — declared
  terms only, no moderator or Go behavior.
- TEST-0064-003 → SCN-0064-003: production render exits nonzero with
  `not enabled`.
- TEST-0064-004 → SCN-0064-004: the local backfill loader ignores
  `team-missions-v1.en.json`, loads the explicit racing/PvP manifests, and the
  existing five-case loopback publication suite passes with the TEAM sidecar
  present.

Standalone render: `python3 -B scripts/seed_missions.py --catalog
seeds/team-missions.json --environment staging --season-id local-training
--render` → 18 items (offline; no AWS/emulator).

Policy: `bash /Users/chiro/Projects/agent-rules/tools/validate-sdd-change.sh
--risk L1 --root "$PWD" --files "$files"` (repo cwd; `$files` lists exactly the
five new paths) → `PASS: SDD structural evidence for risk L1`. Whitespace:
`git diff --no-index --check /dev/null <file>` clean on all five files.


## Delivery recovery verification

The approved catalog files were recovered from the unpushed working tree onto
`feature/chg-0064-team-live-catalog`, based on `origin/staging` `d4abceb`, on
2026-11-29. Re-verification on that clean base:

- `python3 -B -m unittest discover -s tests/unit/seeds -p
  test_team_mission_catalog.py -v` → 3 tests, OK.
- `python3 -B -m unittest discover -s tests/unit/seeds -v` → 45 tests, OK.
- `bash /Users/chiro/Projects/agent-rules/tools/validate-sdd-change.sh --risk
  L1 --root "$PWD" --files /tmp/chg0064-files.txt` → PASS.
- `git diff --check` → clean.

Review hardening after Devin Review found the shared-manifest regression:

- RED: `python3 -B
  tests/integration/infrastructure/dynamodb/test_local_translation_publish.py
  -v` failed four publication cases with `expected all 36 reviewed catalog
  translations, found 42`; the focused Go test was RED at compile time because
  `LoadLocalBackfillTranslationManifests` did not exist.
- GREEN: `go test ./tests/unit/missions/infrastructure/dynamodb -run
  TestLocalBackfillManifestsIgnoreUnrelatedCatalogSidecars -count=1` → OK.
- GREEN: `python3 -B
  tests/integration/infrastructure/dynamodb/test_local_translation_publish.py
  -v` → 5 tests, OK.

Post-archive review corrections (2026-11-29): Devin Review of the recovery PR
found that this hardening round had been implemented without the recorded plan
approval the lifecycle requires. The requester explicitly approved the
corrective plan — keep the backfill guard, add regular-file validation, run the
seed unit suite in CI, and fix the PR description — on 2026-11-29 before any
further spec/RED work. That follow-up behavior work is governed by the
CHG-0068 change, archived at
`specs/changes/archive/2026/CHG-0068-backfill-catalog-ci-hardening/`; this
archive keeps only the original catalog scope and the first backfill guard.

security_role: none (no auth, permissions, or deploy). context: none.
Coverage, mutation, and E2E gates are not required for this localized L1 catalog/tooling scope.
BLUE: no refactor needed — content files are declarative and the test mirrors
existing seed-catalog conventions; no new value object since all terms use the
existing schema. Physical sizes: seed JSON 130 lines, translation 94 lines,
test 121 lines, docs 39 lines, publish.go 95 lines, reviewed manifest 131
lines, backfill test 92 lines. Final scope: the five
catalog and evidence files, the archive index row, and the local-only backfill
compatibility guard in `cmd/local-translation-backfill/publish.go`,
`internal/missions/infrastructure/dynamodb/reviewed_translation_manifest.go`,
and `tests/unit/missions/infrastructure/dynamodb/reviewed_manifest_local_backfill_test.go`.
