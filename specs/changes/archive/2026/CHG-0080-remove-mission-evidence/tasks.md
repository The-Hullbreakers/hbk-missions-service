---
change_id: CHG-0080
artifact: tasks
status: archived
updated: 2026-12-05
---

# Tasks — Remove staged mission evidence media

- [x] Gate 1 — complete plan, spec delta, tests, mapped production scope
      and verification approved by the user in the main Devin session
      2026-12-05 via `common-sdd-portfolio-change` (portfolio plan pairing
      this producer with consumer hbk-web-app CHG-211); approval reused —
      no renewed plan/RED approval. Worktree
      `hbk-missions-service-chg-0080` on
      `feature/CHG-0080-remove-mission-evidence`; no commits, pushes,
      merges, deploys, or PRs.
- [x] Active delta artifacts written (change.md, delta.md, design.md,
      tasks.md) — Gate 2. L2; `canonical_action: modify`,
      `change_action: create_delta`, canonical path
      `specs/capabilities/mission-contract-fulfillment/spec.md`
      (ADDED REQ-MCF-028 + MODIFIED REQ-MCF-007/016/018/019/022 + HTTP
      contract lines).
- [x] T-0080-01 — RED application (TEST-0080-APP-001..008):
      `go test ./tests/unit/missions/application/ -run 'TestRemoveEvidence|TestRequestEvidenceReadHandler_Removed'`
      fails at build — `application.NewRemoveEvidenceHandler` undefined,
      `MeritCredit.Removed` unknown field (all errors on the new surface).
- [x] T-0080-02 — RED domain (TEST-0080-DOM-001..006):
      `go test ./tests/unit/missions/domain/ -run 'TestRemoveEvidence|TestContractSubmit_Removed|TestCanReadOwnEvidence_Removed'`
      fails at build — `RemoveEvidence`, `Removed`, `EvidenceRemoved`
      undefined.
- [x] T-0080-03 — RED boundary (TEST-0080-HTTP-001..006):
      `go test ./tests/integration/http/ -run 'TestRemoveEvidence|TestMediaURLEndpoint_Removed'`
      fails at build — `missionhttp.RemoveEvidenceHandler` undefined,
      `MeritCredit.Removed` unknown field.
- [x] T-0080-04 — RED composition (TEST-0080-E2E-001), behavioral:
      `DYNAMODB_TEST_ENDPOINT=http://localhost:18080 go test -p=1
      ./tests/integration/composition/ -run TestEvidenceRemove -v`
      fails — DELETE answers 404 (route not yet registered).
- [x] T-0080-05 — RED infrastructure (TEST-0080-INF-001):
      `S3_TEST_ENDPOINT=http://localhost:14580 go test
      ./tests/integration/infrastructure/s3/ -run TestEvidenceStore_Delete`
      fails at build — `store.Delete` undefined.
- [x] T-0080-06 — Gate 3 PASS: scoped review of the RED evidence before
      GREEN — every failure names only the missing new surface (compile
      stage for unit/boundary/infra partitions, behavioral 404 for the
      unregistered route); no test fails for an unrelated reason.
      `tools/test-workflow-contract.sh` → "Workflow contract OK";
      `tools/tests/gateway-route-contract.test.sh` → "Gateway route
      contract OK"; `gofmt -l tests/` clean; git status shows only test
      files and the new active change (no production file touched).
- [x] T-0080-07 — GREEN domain: `MeritCredit.Removed`,
      `mission_contract_evidence.go` (`RemoveEvidence`,
      `EvidenceRemoved`, moved `CanSubmitEvidence`/`CanReadOwnEvidence`
      + `!Removed`), `hasStagedEvidence` ignores removed.
      `go test ./tests/unit/missions/domain/` → ok.
- [x] T-0080-08 — GREEN application: `EvidenceObjectRemover`,
      `RemoveEvidenceHandler`, `RequestEvidenceReadHandler` removed-media
      rejection. `go test ./tests/unit/missions/application/` → ok.
- [x] T-0080-09 — GREEN boundary+outer: `interface/http/evidence_remove.go`,
      `detailCredit.Removed`, persistence `Removed` attr (contract item +
      ledger item), `s3.Delete`, composition wiring + route,
      `template.yaml` RouteKey.
      `go test ./tests/integration/http/ -run 'TestRemoveEvidence|TestMediaURLEndpoint'` → 12 tests ok;
      `go test -p=1 ./tests/integration/composition/ -run 'TestEvidenceRemove|TestEvidenceMediaJourney'` → ok;
      `go test ./tests/integration/infrastructure/s3/` → ok.
- [x] T-0080-10 — BLUE: file-size restructure (`mission_contract_review.go`
      → `mission_contract_completion.go`, `contract_store_review.go` →
      `contract_store_pending_credits.go`, `server.go` →
      `server_scheduler.go`); `RequestEvidenceReadHandler` doc updated;
      Clean Architecture/SOLID review — port lives in application, domain
      stays provider-neutral; every maintained source file <150 physical
      lines (pre-existing `evidence_media_e2e_test.go` 249→229 and
      `template.yaml` 462→468 unchanged violations, not worsened by
      design — e2e shrunk, template only gained one RouteKey block).
- [x] T-0080-11 — Behavioral RED replay via `go test -overlay` against
      base (HEAD) production copies: domain + application + http + infra
      partitions fail at build on exactly the new symbols
      (`RemoveEvidence`, `Removed`, `EvidenceRemoved`,
      `NewRemoveEvidenceHandler`) — RED attributable solely to the
      missing implementation; composition behavioral 404 already recorded
      at T-0080-04.
- [x] T-0080-12 — Risk-selected verification:
      `go test -p=1 -tags=integration ./tests/integration/...` on the
      dedicated test containers (DynamoDB :18000, localstack :14566) →
      all packages ok; `gofmt -l .` clean; `go vet -tags=integration ./...`
      clean; `tools/validate-sdd-change.sh` on isolated compose project
      `hbk-missions-service-chg-0080` ports 18090/14590 → **passed**
      (gofmt, vet, unit, integration, race, coverage). Project coverage
      **90.06%** (4193/4656); domain 95.39%, application 93.33%,
      dynamodb 86.97%. Mutation gate (no Go mutation tool — `-overlay`
      probes, CHG-0063/0078 practice): 8/8 mutants killed —
      m1 removed-check dropped → killed by RejectsAlreadyRemoved;
      m2 IN_PROGRESS guard dropped → killed by RejectsNotInProgress;
      m3 flag never persisted → killed by FlagsStagedMedia +3;
      m4 hasStagedEvidence ignores Removed → killed by
      RemovedMediaDoesNotSatisfyEvidence;
      m5 CanReadOwnEvidence ignores Removed → killed by
      RemovedMediaDenied; m6 Delete-before-Save → killed by journal-order
      assertions; m7 delete failure unreported → killed by
      DeleteFailureStillSucceeds; m8 read-handler removed check dropped →
      killed by RequestEvidenceReadHandler_RemovedMediaDenied.
- [x] T-0080-13 — Documentation gate: `docs/API-CONTRACT.md` (route line +
      removal semantics paragraph), `docs/API-GUIDE-FRONTEND.md` (new
      section 7c, renumbered 7d/7e, `removed` field note, media-url error
      note). Security gate note: public route authorization reuses
      `canAdjudicate` (member/adjudicator), no new trust boundary or
      secret; independent portfolio-security review is owned by the main
      session alongside consumer CHG-211.
- [x] T-0080-14 — Independent-review repairs (same worktree, RED→GREEN):

      1. **MEDIUM — shared-media phantom twin.** `confirm()` does not
         dedupe `MediaURI`, so two pending credits can reference one blob;
         flagging only the first left an un-removed twin still satisfying
         `hasStagedEvidence` after the blob delete. `RemoveEvidence` now
         flags EVERY pending credit matching the URI (all-or-none:
         un-removed match → flag all; only removed/unknown matches →
         ErrEvidenceMediaInvalid). Decision: flag-all is the minimal
         approved-semantics fix — rejecting duplicate media_uri at confirm
         time was not added (would widen contract behaviour beyond the
         repair). RED: TEST-0080-DOM-007
         `TestRemoveEvidence_FlagsAllCreditsSharingMedia` (both flagged,
         submit fails EVIDENCE_REQUIRED, read denied).
      2. **MEDIUM/LOW — doc status code.** `API-GUIDE-FRONTEND.md` §7c
         corrected `CONTRACT_NOT_FOUND` 404→422 to match the handler and
         sibling evidence routes. Documentation only; handler unchanged.
      3. **LOW — removal-state oracle.** `RequestEvidenceReadHandler`
         member path now checks `CanReadOwnEvidence` BEFORE
         `EvidenceRemoved`: a member probing any media not on their own
         live credit gets uniform `ErrCallerNotAuthorized` (403) whether
         the credit is live or removed; reviewer keeps 422
         `EVIDENCE_MEDIA_INVALID`. RED: TEST-0080-APP-008 updated (member
         403 / reviewer 422), TEST-0080-APP-009 new (foreign live+removed
         both 403), TEST-0080-HTTP-006 member→403, TEST-0080-HTTP-007 new
         reviewer→422, e2e member assert updated 422→403.
      4. **LOW — ledger leg untested.** TEST-0080-INF-002
         `TestContractStore_SaveApprovedPersistsRemovedFlag`: two
         media-backed credits, retract one, submit via the other,
         approve → the removed credit's `MERIT_CREDIT` item persists
         `Removed=true`; the live credit's item has no `Removed` attr.
      5. **LOW — raced submit 422 INVALID_REQUEST.** Trivially achievable
         → implemented: shared `recheckInProgress` helper re-reads the
         stored contract once after a fenced-Save failure; if stored state
         left IN_PROGRESS the error resolves `ErrContractNotInProgress`
         (422 CONTRACT_NOT_IN_PROGRESS), else the original error passes
         through. Applied to `SubmitContractHandler` and
         `RemoveEvidenceHandler` (same race on the new route). RED:
         TEST-0080-APP-010 (raced remove), TEST-0080-APP-011 (raced
         submit). Caveat: a failure caused by a departed/dispute-set
         mismatch while state still reads IN_PROGRESS keeps the generic
         error — correct by design.

      Verification after repairs: `go build ./...`, `gofmt -l .`,
      `go vet -tags=integration ./...` clean; `go test ./tests/unit/...`
      all ok; affected integration on dedicated containers
      (DynamoDB :18000, localstack :14566) — `tests/integration/http`
      evidence suites 14 tests ok, `TestEvidenceRemoveJourney_EndToEnd`
      ok, `TestContractStore_SaveApproved*` incl. INF-002 ok,
      `tests/integration/infrastructure/s3` ok. All maintained files
      <150 lines (`evidence_remove_test.go` split →
      `evidence_remove_helpers_test.go`).

      **Noted decisions:** member removal of a teammate's staged media is
      spec-sanctioned (roster scope via `canAdjudicate`) — recorded, not
      changed. Save-before-Delete ordering kept per contract semantics.
      **Residual risk (pre-existing, unchanged):** the generic writer
      `Save` fences state + departed/dispute sets but not the
      pending-credits list — a raced evidence/remove write could lose a
      concurrently staged credit (lost update); predates this change,
      DynamoDB condition not widened.
- [x] Final human review APPROVED 2026-12-05 via `/common-sdd-verify-spec`;
      consolidation/archive executed in this worktree: delta merged into
      `specs/capabilities/mission-contract-fulfillment/spec.md`
      (last_consolidated_change: CHG-0080), `specs/index.md` updated
      (capability row + single archived row), change moved to
      `specs/changes/archive/2026/CHG-0080-remove-mission-evidence/` with
      outcome fields (archived, canonical_paths, archive_path,
      verified_at, source_revision, context_scope: none).
      Phase 5 validation: paths resolve, no active copy,
      `tools/validate-sdd-change.sh` passed (coverage 90.11%).
