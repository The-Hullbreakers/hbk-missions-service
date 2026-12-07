---
change_id: CHG-0083
artifact: tasks
status: archived
updated: 2026-12-06
---

# Tasks — Contract evidence gallery

Approval: portfolio plan approved 2026-12-06, CHG-0083 + CHG-217 (reused;
no new Gate 1). Layer order: Application RED -> Domain RED/GREEN/BLUE ->
Application GREEN/BLUE -> Boundary RED -> outer GREEN -> BLUE.

## T-1 — Application RED: member path demands contract-scoped read

- Tests: `tests/unit/missions/application/evidence_read_gallery_test.go`
  (new) — member grant for teammate-staged URI (team recipient), member
  grant on terminal contract, member denied for unstaged-prefix object,
  member denied for retracted URI (same 403 shape), reviewer unchanged.
- Doubles: hand-written `ContractReader`/`EvidenceObjectReader` fakes.
- RED reason: `CanReadContractEvidence` does not exist → compile fail is
  NOT the RED; tests assert grants the current code denies (classified
  RED-DOMAIN-DEMANDED via the application use case).
- Command: `go test ./tests/unit/missions/application/ -run TestRequestEvidenceRead_Member|TestRequestEvidenceRead_Reviewer -v`
- Gate: Gate 3-APPLICATION (test-evidence review).
- Status: done — RED: the two member-grant tests failed with `caller is
  not authorized for this contract` (assertion-level, demanding the
  contract-scoped rule); the three guard tests passed.

## T-2 — Domain RED: manifest + CanReadContractEvidence

- Tests: `tests/unit/missions/domain/contract_evidence_gallery_test.go`
  (new) — manifest recorded on confirm, dedup by uri, verdict prune,
  retract drop, replace swap, reject keeps history; teammate allowed,
  departed denied, retracted denied, terminal allowed.
- Update flipped legacy domain tests in
  `contract_evidence_readback_test.go` (rename to new rule; foreign
  recipient → allowed, team → allowed, adjudicated → allowed).
- RED reason: methods do not exist → add minimal stubs so tests compile;
  assertion failures = RED (compile-level demand recorded first).
- Command: `go test ./tests/unit/missions/domain/ -run 'AttachedEvidence|CanReadContractEvidence' -v`
- Gate: Gate 3-DOMAIN.
- Status: done — RED 2026-12-06: compile-level demand for
  `AttachedEvidence`/`CanReadContractEvidence`, then assertion-level RED
  with stubs (11 failures: 6 manifest + 5 read-rule; 5 guard tests
  passing). Gate 3 check: every failure maps to the mapped domain files;
  no weakened assertions.

## T-3 — Domain GREEN/BLUE

- `internal/missions/domain/evidence_media.go` (new): `EvidenceMedia`,
  `AttachedEvidence`, `RestoreEvidenceMedia`, `attachEvidence`/`dropEvidence`
  helpers, `CanReadContractEvidence`.
- `mission_contract.go`: field + derive-from-pending in
  `NewMissionContractFromState`.
- `mission_contract_confirm.go`: record on `confirm`.
- `mission_contract_evidence.go`: drop on `RemoveEvidence`, swap on
  `ReplaceEvidence`, remove `CanReadOwnEvidence`.
- `mission_contract_review.go`: `applyVerdict` prunes; `Reject` keeps.
- Command: `go test ./tests/unit/missions/domain/...`
- Gate: LAYER-GATE-DOMAIN.
- Status: done — all domain tests green 2026-12-06.

## T-4 — Application GREEN/BLUE

- `request_evidence_read.go`: member gate calls
  `CanReadContractEvidence`; comments updated.
- Command: `go test ./tests/unit/missions/application/...`
- Gate: LAYER-GATE-APPLICATION.
- Status: done — green 2026-12-06 after flipping the four retired
  solo-only expectations (`MemberReadsOtherRecipientMedia`,
  `TeamMemberReadsTeamMedia`, `MemberReadsAfterAdjudication`,
  `RemovedMediaLeavesManifest`).

## T-5 — Boundary RED → Interface GREEN

- Tests: `tests/integration/http/evidence_gallery_test.go` (new) —
  member 200 on teammate-staged media, member 200 on COMPLETED contract,
  outsider 403, foreign URI 422, member detail `evidence_media`, reviewer
  detail `evidence_media`.
- Update flipped boundary tests in `evidence_read_grant_test.go`
  (foreign-recipient and team cases become 200) and extend the detail
  test decode struct.
- Production: `contract_detail_projection.go` (`detailEvidenceMedia` +
  field + mapping); `memberContractDetail` untouched field.
- Command: `go test -tags=integration ./tests/integration/http/ -run 'Gallery|MediaURL|ContractDetail' -v`
- Gate: Gate 3-BOUNDARY then interface GREEN.
- Status: done — RED: both `evidence_media` detail tests failed
  (`[] should have 1 item`); media-url grants already green via the thin
  handler. GREEN via `contract_detail_media.go` + projection; E2E
  flipped to the approved contract (post-adjudication member 200).

## T-6 — Infrastructure GREEN + boundary-scope RED/GREEN

- Tests: `tests/integration/infrastructure/dynamodb/contract_evidence_gallery_test.go`
  (new) — manifest round-trips save/load; survives `SaveApproved` and
  `SaveRejected`; `SaveEvidenceRemoval` persists the dropped entry.
- Production: `contract_store_evidence_media.go` (new:
  to/from attribute), `contract_item.go`, `contract_store_mapping.go`,
  `contract_store_evidence_removal.go` (add `EvidenceMedia` to update).
- Command: `go test -tags=integration ./tests/integration/infrastructure/dynamodb/ -run TestContractStore_Evidence -v`
  against docker-compose.test.yml (DYNAMODB_TEST_ENDPOINT=http://localhost:18000).
- Status: done — RED: `EvidenceManifestSurvivesRejection` failed
  (`[] should have 1 item`), proving the persisted attribute is
  required. GREEN via the attribute ser/deser, item write, mapping
  rehydrate, and `SaveEvidenceRemoval` update; all four tests green.

## T-7 — BLUE + full verification

- `go test ./tests/unit/...` all green; `gofmt -l .`; `go vet`.
- File-length audit (<150 physical lines per maintained file): the
  over-limit `contract_detail_projection.go` (157) was split —
  media wire types moved to `contract_detail_media.go`; longest changed
  production file is `mission_contract.go` (143).
- Mutation probes: each new branch has a killing test —
  `SharedURISurvivesVerdict` (keep guard), `PrunedOnVerdict` (detach),
  `PersistedManifestRetractedDenied` (retraction guard), `DedupesByURI`
  (attach-once), `RemovedMediaLeavesManifest` (Removed-skip), and the
  roster-guard denials (departed/outsider/unattached).
- Coverage ≥90% affected scope via validate script.
- `tools/validate-sdd-change.sh` green; record results in verification.
- Status: done — validate run 2026-12-06 (own compose namespace,
  DYNAMODB_TEST_PORT=18100 / S3_TEST_PORT=14666): gofmt clean, vet clean,
  unit+integration+race all green, project coverage 90.09%
  (domain 95.16%, application 92.02%, dynamodb 87.45%).
  Docs gate: `docs/API-CONTRACT.md` and `docs/API-GUIDE-FRONTEND.md`
  updated for the member gallery + `evidence_media` field.
  Note: one transient `season_scheduler` composition failure on the
  shared table during the first full run; rerun green — unrelated flake.

## T-8 — Repair independent review findings + re-validate

- MEDIUM: `detachEvidenceIfUnreferenced` keep-path re-points the manifest
  entry to the surviving carrier's coordinates and skips `Removed`
  credits; `SharedURISurvivesVerdict` asserts the surviving carrier.
- LOW: `AttachedEvidence` omits retracted URIs (same guard as the read
  grant); assertion added in `contract_evidence_remove_test.go`.
- LOW: derivation sorted by `ConfirmationID` for deterministic
  coordinates (`DeriveEvidenceMedia_DeterministicAcrossSliceOrder`).
- LOW (docs): `evidence_read.go` header now describes the contract-scoped
  manifest gate. NIT: compound assertions split in
  `evidence_confirm_media_test.go`. `mission_contract.go` back under 150
  via `deriveEvidenceMedia` helper (138 lines).
- Status: done — validate rerun 2026-12-06 (namespace `chg0083-validate`,
  ports 18100/14666): gofmt/vet clean, unit+integration+race green,
  project coverage 90.10% (domain 95.23%, application 92.02%,
  dynamodb 87.38%), `SDD validation passed`.
