---
change_id: CHG-0077-hbk-mission-catalog-refresh
status: archived
validation_status: passed
final_human_approval: approved
risk: L2
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/mission-board/spec.md
execution_mode: sequential
primary_workflow: WORKFLOW-GO_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_BDD_SPECIFICATION_WORKFLOW
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
base_commit: e51a6d784f6e4e1784c8103bff989d4cae55147e
branch: feature/CHG-0077-hbk-mission-catalog-refresh
created_at: 2026-12-05
verified_at: 2026-12-05
reviewer: user
archive_path: specs/changes/archive/2026/CHG-0077-hbk-mission-catalog-refresh/
source_revision: e51a6d784f6e4e1784c8103bff989d4cae55147e plus reviewed working-tree diff
context_scope: none
---

# CHG-0077 — HBK mission catalog refresh

## User story

US-0077-001: As a mission catalog operator, I want one safe manual way to publish
the reviewed 203-mission HBK catalog while retaining First Blood, so staging and
local environments offer the current mission set without carrying obsolete catalogs.

US-0077-002: As a mission catalog operator, I want a separately confirmed prune
command, so stale mission definitions and offers can be removed without touching
contracts, seasons, ledgers, or member data.

## Approval

Gate 1: the complete plan was approved by the requester on 2026-12-05 after
selecting: staging+local content scope, physical stale DEFINITION/OFFER cleanup,
manual operator scripts, and preservation of First Blood. A follow-up approval
authorized the minimal deployment compatibility repair: the existing deploy seed
entry point must not reference deleted legacy racing content; no automatic prune,
IAM, permission, or secret change is included.

## Scope

- Adopt the 18 explicit HBK catalogs and their 18 English translation files as
  the canonical seed content, keeping `intro-missions.json` and First Blood.
- Extend the existing seed operator entry point so its default catalog is the
  environment-eligible HBK catalog collection. Explicit `--catalog` behavior remains.
- Add an operator prune script with dry-run evidence, explicit `--apply`, remote
  confirmation, and batched deletes limited to exact retired legacy DEFINITION/OFFER rows.
- Update local bootstrap and season-preview loaders to use the same collection.
- Remove obsolete legacy racing, PvP, competitive and team catalog data, translations,
  and tests whose only purpose was those retired files.
- Update operator documentation and seed validation tests.
- Preserve the existing deploy command shape so the current workflow does not break;
  no workflow/IAM change is expected unless verification proves otherwise.

## Non-goals

- No production publication of the 203 new missions: their catalogs remain staging-only.
  Local uses the staging content selector. Production default seeding is First Blood only.
- No automatic destructive pruning in CI/CD and no remote write during this change.
- No deletion or mutation of CONTRACT, SEASON, MERIT_CREDIT, ledger, identity, or user rows.
- No service domain, application, public API, Lambda, IAM, secret, or dependency change.

## Risk and rollback

L2: operator tooling, catalog data, deploy-compatible seed behavior, and destructive
cleanup capability. The prune command is not wired to deployment and is fail-closed
for remote targets. Rollback of files is a Git revert; already deleted remote rows are
not automatically recoverable, so operators must review dry-run output before `--apply`.


## Final review and outcome

Final human review: approved by the requester on 2026-12-05 with "all good"
after the executed evidence, security re-review, residual prune risk, deployment
compatibility note, and no-real-table-write caveat were presented. The exact
canonical action was confirmed as `not_affected`: no durable capability behavior
or canonical spec text is merged. The operator tooling, catalog data, tests, and
documentation are the change outcome.

```yaml
status: archived
validation_status: passed
reviewer: user
verified_at: 2026-12-05
canonical_paths:
  - specs/capabilities/mission-board/spec.md
canonical_merge: none — canonical_action not_affected
archive_path: specs/changes/archive/2026/CHG-0077-hbk-mission-catalog-refresh/
source_revision: e51a6d784f6e4e1784c8103bff989d4cae55147e plus reviewed working-tree diff
context_scope: none
context_reason: repository-local operator tooling evidence is fully preserved in the archived change; no durable cross-session AI context is justified
residual_risk: remote seed/prune execution remains manual; prune permanently deletes only the exact 48 retired mission codes after operator review, and deleted remote rows are not automatically recoverable
```


## Delivery reconciliation

After archival, the feature branch was rebased from its original base onto
`origin/staging` `369ad1e3ebcd20d4a83c10fe0ee33a277220ea9a`. PR #15 was opened
at `https://github.com/The-Hullbreakers/hbk-missions-service/pull/15`. The first
CI run exposed a test-only fixed-category assumption in the season preview
journey; the journey now uses the seeded contract's actual category. This does
not change the approved catalog, tooling, prune, or production behavior.
