---
change_id: CHG-0080
artifact: design
status: archived
updated: 2026-12-05
---

# Design — Remove staged mission evidence media

## Domain

- `internal/missions/domain/merit_credit.go`: add `Removed bool` to
  `MeritCredit` (documented: media retracted while the credit is staged;
  `MediaURI` is preserved for audit).
- New `internal/missions/domain/mission_contract_evidence.go`: the
  evidence aspect of `MissionContract` — moves `CanSubmitEvidence` and
  `CanReadOwnEvidence` out of the 161-line `mission_contract.go` and adds:
  - `RemoveEvidence(uri MediaURI) error` — `ErrContractNotInProgress`
    unless `State == ContractInProgress`; scans `pendingCredits` for a
    credit with `MediaURI == uri`; absent or already-removed resolves
    `ErrEvidenceMediaInvalid`; otherwise sets `Removed = true` on the
    stored map entry and keeps `MediaURI`.
  - `EvidenceRemoved(uri MediaURI) bool` — true when a pending credit
    records `uri` with `Removed`.
  - `CanReadOwnEvidence` additionally requires `!credit.Removed` so a
    removed reference can never qualify.
- `internal/missions/domain/mission_contract_review.go`:
  `hasStagedEvidence` requires `MediaURI != "" && !Removed`. The file is
  at the 150-line limit, so `completionCredit`/`CompletionObjectiveID`
  move to `mission_contract_completion.go` (BLUE restructure, no
  behavior change).

## Application

- `internal/missions/application/evidence_media_ports.go`: add
  `EvidenceObjectRemover interface { Delete(uri domain.MediaURI) error }`;
  `EvidenceBlobStore` embeds it.
- New `internal/missions/application/remove_evidence.go`:
  `RemoveEvidenceHandler{contracts, writer, objects, report}`.
  `Handle(identity, contractID, objectID)`:
  1. `contracts.Get(contractID)` — propagate errors.
  2. `canAdjudicate(identity, contract)` → `ErrCallerNotAuthorized`.
  3. `domain.NewMediaURI(contract.MediaPrefix()+objectID,
     contract.ContractID)` → `ErrEvidenceMediaInvalid` on malformed
     (empty/traversal/foreign-equivalent) object ids.
  4. `contract.RemoveEvidence(uri)` — domain state and staging guards.
  5. `writer.Save(contract)` — flag persisted before any storage call.
  6. `objects.Delete(uri)` — error reported via the injected
     `report func(error)` callback (`WithDeleteFailureReporter`,
      following the season-scheduler callback pattern), then `nil`.
- `internal/missions/application/request_evidence_read.go`: after
  `NewMediaURI` validation and before the member staged-credit gate,
  `contract.EvidenceRemoved(uri)` → `ErrEvidenceMediaInvalid`. Applies to
  reviewers and members alike, before `objects.Exists`.

## Interface (HTTP)

- New `internal/missions/interface/http/evidence_remove.go`:
  `RemoveEvidenceHandler(app)` registers
  `DELETE /api/v1/missions/contracts/{contract_id}/evidence/{object_id}`,
  resolves identity (401), calls `app.Handle(identity, contractID,
  objectID)`, maps `ErrCallerNotAuthorized` → 403, other errors → 422 +
  `PublicCode`, success → `204` with no body.
- `internal/missions/interface/http/contract_detail_projection.go`:
  `detailCredit` gains `Removed bool \`json:"removed,omitempty"\``
  populated from `credit.Removed`; `memberContractDetail` unchanged —
  member projection inherits the flag automatically.

## Infrastructure

- `internal/missions/infrastructure/dynamodb/contract_store_review.go` is
  at the 150-line limit: `pendingCreditsToAttribute` /
  `pendingCreditsFromItem` move to new
  `contract_store_pending_credits.go`, which serializes `Removed` as a
  `BOOL` member when true and restores it via `getBool`.
- `internal/missions/infrastructure/dynamodb/merit_ledger_save.go`:
  `creditItem` writes `Removed` (`boolToAttribute`) when set, so the flag
  survives approval into the ledger.
- `internal/missions/infrastructure/s3/evidence_store.go`: `Delete(uri)`
  issues `DeleteObject` on the same bucket; `types.NotFound` /
  `NoSuchKey` resolve as success (S3 delete is idempotent).

## Composition / Deployment

- `internal/missions/composition/server.go` (153 lines) exceeds the
  line budget once the new route lands: the scheduler construction block
  moves to `server_scheduler.go` (`startSeasonScheduler`), keeping every
  `mux.Handle("/api/...")` call inside `server.go` because
  `tools/tests/gateway-route-contract.test.sh` inventories mux routes
  from that file only. Add `removeApp` wiring and
  `mux.Handle("DELETE ...", auth.Authenticate(missionhttp.RemoveEvidenceHandler(removeApp)))`
  next to the other evidence routes.
- `template.yaml`: `MissionsEvidenceRemoveRoute` with
  `RouteKey: DELETE /api/v1/missions/contracts/{contract_id}/evidence/{object_id}`
  merging `*RouteProps` (existing AWS_PROXY integration).
- `docs/API-CONTRACT.md`, `docs/API-GUIDE-FRONTEND.md`: document the new
  route and the `removed` field.

## Test strategy

- TEST-0080-DOM-001..005 (`tests/unit/missions/domain/contract_evidence_remove_test.go`):
  happy path flags credit and keeps `MediaURI`; non-`IN_PROGRESS`;
  unknown media; already-removed; `Submit` returns `EVIDENCE_REQUIRED`
  when the only media credit is removed. Expected RED: compile —
  `RemoveEvidence`/`Removed` undefined.
- TEST-0080-APP-001..008 (`tests/unit/missions/application/evidence_remove_test.go`):
  unauthorized caller; not-in-progress; unknown media; `Delete` invoked
  after `Save` with the validated uri (ordered recorder fake); delete
  failure still succeeds and invokes the reporter; malformed object id;
  read handler rejects removed media for member and reviewer before
  `Exists`. Expected RED: compile — `RemoveEvidenceHandler`,
  `EvidenceObjectRemover` undefined.
- TEST-0080-HTTP-001..006 (`tests/integration/http/evidence_remove_test.go`):
  204 happy path; 403 outsider; 422 not-in-progress; 422
  unknown/traversal `object_id`; idempotent second DELETE → 422;
  media-url for removed media → 422 `EVIDENCE_MEDIA_INVALID`. Expected
  RED: compile — `missionhttp.RemoveEvidenceHandler` undefined.
- TEST-0080-E2E-001 (`tests/integration/composition/evidence_remove_e2e_test.go`):
  upload grant → confirm → DELETE 204 → `media-url` 422 → member detail
  `pending_credits[0].removed == true` → second DELETE 422; reviewer
  media-url also 422. Expected RED: 404 (route unregistered) once fakes
  compile.
- TEST-0080-INF-001 (`tests/integration/infrastructure/s3/evidence_store_test.go`):
  `Delete` removes a stored object (`Exists` false afterwards) and a
  second `Delete` on the phantom key succeeds.
- Doubles updated to satisfy the widened `EvidenceBlobStore`:
  `fakeEvidenceStore` (unit), `evidenceBlobFake` (http), `blobStoreFake`
  (composition — moved to a shared `blob_store_fake_test.go`).

## Inside-out sequence

Application RED (port doubles) → Domain RED/GREEN/BLUE →
`LAYER-GATE-DOMAIN` → Application GREEN/BLUE → `LAYER-GATE-APPLICATION`
→ Boundary RED → GREEN → Infrastructure (dynamodb + s3) → Interface →
Composition GREEN → BLUE.
