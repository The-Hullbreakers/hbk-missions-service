# CHG-0070 - Verification record

Status: implementation complete on
`feature/chg-0070-ranked-messages`; all mandated focused and regression
checks executed and passing. Final human review and consolidation
pending — nothing is archived.

## Executed commands and results

| ID | Layer / command | Result |
| --- | --- | --- |
| TEST-0070-001/002 | Application RED: `go test ./tests/unit/... -run 'RankedMessages|SeasonRecap'` | RED recorded: build failed listing only the intended missing symbols (`application.SeasonRecapPlacement`, `RankedIntroID`, `NewGetRankedMessagesHandler`, `NewAcknowledgeRankedMessageHandler`, `SeasonRecapStager`, `SeasonRecapCommitter`, `WithSeasonRecap`, `domain.ErrRankedMessageNotFound`) |
| TEST-0070-001/002 | Application GREEN/BLUE: same command `-count=1` | 19 tests PASS in `tests/unit/missions/application` (7 GET + 6 ACK + 6 finalizer recap), hand-written port doubles only |
| TEST-0070-004 | HTTP unit: `go test ./tests/unit/missions/interface/http -run 'RankedMessages' -count=1` | 6 tests PASS (401 closed, exact contract JSON, `[]` not null, `private, no-store`, 204, 404 `RANKED_MESSAGE_NOT_FOUND`) |
| TEST-0070-003/005/006 | Infrastructure + boundary: `go test -p=1 ./tests/integration/... -run 'RankedMessages|SeasonRecap' -count=1` | 11 tests PASS, explicitly confirmed not skipped: 8 in `tests/integration/infrastructure/dynamodb` (untagged, real DynamoDB Local per-test tables) + 3 in `tests/integration/composition` (untagged, real `NewServer` + real HTTP) |
| Regression unit | `go test ./tests/unit/...` | all packages PASS |
| Regression integration | `go test -p=1 ./tests/integration/... -run 'Finalize|Adjudication|OverallStandings' -count=1` | all PASS (untagged suite) |
| Extra assurance | `go test -tags=integration -p=1 ./tests/integration/... -run 'Finalize|Adjudication|Freeze|OverallStandings' -count=1` | all PASS incl. dormant tagged e2e (200-player manifest, integrity) |
| Hygiene | `git diff --check`; `gofmt -w` on touched files; `go vet ./...` | clean |

## Coverage notes

- Focused unit total: 25 PASS (19 application + 6 http). Integration
  total: 11 PASS. Combined 36 focused tests, zero failures, zero skips.
- Constant-size commit proven by `TestSeasonRecap_ConstantSizeCommitWithManyPlayers`
  (120 recipients; commit transaction stays 4 items — season update,
  manifest, recap marker, order row — while staged rows are sequential
  conditional puts).
- Rank parity proven through the real `ListOverallCredits` +
  `ProjectOverallStandings` path including the completed-contract
  tie-break (`TestSeasonRecap_FinalizePublishesProjectedPlacement`).
- Latest-only ordering proven by cutoff-ordered index
  (`TestSeasonRecap_LatestPublishedRecapWins`,
  `TestRankedMessages_SuccessorRecapHidesOlderAndStaysAckable`).

## Gates not run / honest limits

- Mutation testing and the project coverage gate were not executed —
  no mutation tooling run was requested or available in this session;
  coverage was not measured. Reported as not run, not claimed.
- The tagged (`-tags=integration`) suite was run once scoped to
  finalize/standings regressions and passed; it is not part of CI's
  two commands (`go test ./tests/unit/...`,
  `go test -p=1 ./tests/integration/...`).
- No deploy, no consolidation, no canonical spec or index writes —
  per plan, canonical REQ-SCC-004/020/021 merge happens only after the
  lead's final cross-repo review.
- DynamoDB Local: reused the existing `hbk-missions-dynamodb-test`
  container on `http://localhost:18000` (default
  `DYNAMODB_TEST_ENDPOINT`); it was stopped and is now left running.
  Tests create per-test tables (`hbk-chg0070-*`), no shared-state
  cleanup needed.

## Behavioral assumptions recorded

- `season-recap:<season-id>` is eligible for acknowledgement whenever
  the published recap holds the caller's own placement, including older
  published recaps — matching the frozen contract.
- The constant intro is acknowledgeable by any authenticated caller.
- An official season finalized with zero credited recipients still
  publishes a recap marker (empty snapshot roundtrip); callers simply
  hold no placement, so no message appears.
- Recap publication is not backfilled: seasons finalized before this
  change or via an unwired commit produce no marker.

## Post-review re-verification (final diff)

Re-run after the later edits (concurrent recap staging, tightened
HTTP error headers, escaped `%3A` acknowledgement-path test, and the
mismatched attempt/cutoff recap integration test):

- `go build ./...` and `go vet ./...` → clean.
- `go test ./tests/unit/...` → all packages PASS.
- `go test -p=1 ./tests/integration/...` (untagged, DynamoDB Local on
  `http://localhost:18000`) → all packages PASS, including
  `tests/integration/composition` (3 ranked-messages boundary tests)
  and `tests/integration/infrastructure/dynamodb` (recap store,
  finalize, mismatched-cutoff suppression).
- `git diff --check` → clean.

Limitations unchanged: mutation testing and the project coverage
gate were not executed; no live authenticated gateway E2E (no local
identity service/session) — the authenticated boundary is covered by
the composition integration tests through the real `NewServer` HTTP
router. The earlier `security-review.md` snapshot predates the
concurrent-staging and header-tightening edits; a scoped re-check of
those deltas is recorded in the final review notes.

## Final-review fixes applied after independent reviews

- `AcknowledgeRankedMessageHandler` 204 now sends
  `Cache-Control: private, no-store` for contract uniformity.
- Independent PR review (no Critical/High) flagged two Medium items:
  (a) `SaveApproved` zero-credit fencing — confirmed intentional and
  now documented in design.md; (b) frontend `list()` shared the
  write-only `NO_RETRY` policy — fixed in CHG-201 so the read keeps
  default refresh-and-retry while `acknowledge` stays no-retry.
- Security re-review confirmed all prior controls still hold on the
  final diff (session-derived identity, player-bound keys, idempotent
  ack, no-store reads, no partial publish, account-switch ack safety).
  Residual notes recorded for rollout: `StageRecap` fans out with
  bounded workers but no per-call deadline (matches existing
  `transact` convention); staged rows under an abandoned lock have no
  TTL; one staging smoke PUT with a literal `season-recap:` id is
  recommended on staging to cover the deployed API Gateway hop.

## Post-archive review fixes (second independent review round)

A follow-up independent review of the published diff found no
Critical/High issues; its findings were fixed on the same branch:

- Recap placement SK now includes the cutoff key
  (`<attemptID>#<cutoffKey>#<playerID>`): a force-recovered lock that
  re-mints a cutoff under the same deterministic attempt ID stages
  under fresh keys instead of conflicting permanently. Covered by
  `TestSeasonRecap_ReacquiredCutoffStagesUnderNewKey`.
- `StageRecap` rejects standings whose `SeasonID` differs from the
  attempt's, matching `PlacementFactStager` parity
  (`TestSeasonRecap_RejectsStandingsFromAnotherSeason`).
- Season IDs are charset-constrained to ASCII alphanumerics/hyphens
  (≤128 chars) at `NewActiveSeason` and scheduled-season creation,
  keeping `#`, `:` and whitespace out of composite keys and public
  message IDs.
- Ranked-message acknowledgement IDs are length-bounded (256 chars);
  oversized IDs return `ErrRankedMessageNotFound` before any read or
  write.
- `PublishedRecapPlacement` re-verifies stored `SeasonID`/`PlayerID`
  attributes against the resolved marker key.
- Ranked-message 500 responses now use `INTERNAL_ERROR` instead of the
  `INVALID_REQUEST` fallback, and the `loadCompletedContracts` retry
  backoff is context-aware.
- Residual accepted notes: the `SaveApproved` unconditional fence adds
  one transaction item against the 100-item cap (documented
  trade-off); there is no gateway-level authorizer, consistent with
  every existing route; staging workers still have no per-call deadline
  and staged rows carry no TTL (unchanged rollout notes).

## Consolidation validation (approved final diff)

Executed after the final review fixes and before canonical consolidation:

- `gofmt -l .` → no output / PASS.
- `go vet ./...` → PASS.
- `go test ./tests/unit/...` → all packages PASS.
- `DYNAMODB_TEST_ENDPOINT=http://localhost:18000 go test -p=1 ./tests/integration/...` → all packages PASS.
- `DYNAMODB_TEST_ENDPOINT=http://localhost:18000 go test -race -p=1 ./tests/unit/... ./tests/integration/...` → all packages PASS.
- Coverage: domain 92.8%, application 91.8%, DynamoDB infrastructure package 72.3% (the package includes unrelated legacy adapters); affected DynamoDB files weighted together at 88.4%, with ranked recap staging at 92.2% and contract review at 98.2%. Error branches in the remaining affected infrastructure paths are covered by integration behavior rather than artificial unit seams.
- Mutation testing remains not run because no project mutation tooling exists in this repository. The user reviewed the recorded limitation and approved continuation with consolidation, commit, push, and PR on 2026-12-02 (`se ve bien continua...`).
