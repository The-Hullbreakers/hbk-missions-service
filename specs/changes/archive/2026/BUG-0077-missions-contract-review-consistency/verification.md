---
change_id: BUG-0077
artifact: verification
status: implemented
updated: 2026-12-05
---

# Verification — BUG-0077

## Planned Gates

- Scoped Gate 3-APPLICATION/DOMAIN before core production edits.
- Scoped Gate 3-BOUNDARY before outer production edits.
- Focused RED/GREEN evidence for every task in `tasks.md`.
- Full unit, integration, race, build/vet, formatting, coverage, mutation,
  critical-E2E, documentation, cleanup, security, independent security, and
  independent PR reviews.

## Evidence Log

Pending implementation. Exact commands and results will be appended here and
referenced under `evidence/`.

## Critical E2E Plan

```gherkin
Feature: Mission contract review consistency

  Scenario: A submitted contract frees capacity without freeing the definition
    Given a player at the active-contract limit has media-backed progress on definition X
    When the player submits the contract for review
    Then the player can accept a different definition
    And accepting definition X is still rejected

  Scenario: Competing verdicts leave coherent contract and ledger state
    Given two reviewers hold verdict snapshots of one pending contract
    When one verdict commits and the stale verdict write runs
    Then the stale verdict conflicts atomically
    And the first verdict remains the only contract and ledger effect

  Scenario: A member cannot erase a moderator dispute resolution
    Given a moderator resolved a member dispute
    When the member submits another dispute for the same objective
    Then the service rejects the duplicate
    And the stored dispute remains resolved with moderator attribution
```

## Gate 3-APPLICATION/DOMAIN — passed (2026-12-04)

- Scope: application + demanded domain core for REG-0077-01/04.
- RED evidence: `evidence/t1-t2-application-red.txt` — both focused
  application tests fail behaviorally because the handlers invoke generic
  `Save` and never the focused `SaveRejected`/`SaveNewDispute` ports;
  `evidence/t3-domain-red.txt` — narrow missing-symbol RED on
  `domain.ErrDisputeAlreadyExists`, the exact domain invariant needed by the
  duplicate-dispute tests.
- Test rationale: application tests use hand-written outgoing-port spies with
  no assertions or business rules; domain tests use real domain objects. Both
  are the lowest correct levels and use Arrange/Act/Assert with one use-case or
  domain call in Act.
- Harness-only files changed before RED: the three listed unit test files. No
  production files were changed (`git diff --name-only` showed tests only;
  active SDD artifacts are untracked governance files).
- Mapped production authorized by this gate:
  `internal/missions/application/review_contract.go`,
  `internal/missions/application/dispute.go`,
  `internal/missions/domain/dispute.go`, and
  `internal/missions/domain/errors.go`.
- Result: passed. Proceed only with the mapped core GREEN/BLUE scope.

## Gate 3-BOUNDARY — passed (2026-12-04)

- Scope: infrastructure and public HTTP boundary for REG-0077-01/02/03/04.
- RED evidence:
  - `evidence/t6-submit-red.txt` — behavioral RED: after submit, the player's
    active-set size remains 1 instead of 0 while state becomes pending.
  - `evidence/t7-pagination-red.txt` — behavioral RED: the later-page pending
    contract `zz-pending` is omitted and the queue is empty.
  - `evidence/t5-t8-infrastructure-red.txt` — narrow compile RED exactly on the
    approved missing focused adapter methods `SaveRejected` and
    `SaveNewDispute`; no unrelated package failure.
  - `evidence/t9-http-red.txt` — behavioral boundary RED: duplicate resolved
    dispute returns stable-code fallback `INVALID_REQUEST` rather than
    `DISPUTE_ALREADY_EXISTS` (the core domain rejection already exists; HTTP
    mapping is the missing outer behavior).
- Test rationale: infrastructure tests use real DynamoDB Local tables and the
  application use case where applicable; HTTP uses the real handler and
  hand-written store double. Each has Arrange/Act/Assert structure and one
  persistence/use-case/public-boundary call in Act.
- Harness-only files changed before RED: listed test files and HTTP test
  doubles. Production files already changed only inside the passed core scope
  (`application`/`domain`); no outer production file was changed.
- Mapped outer production authorized by this gate:
  `internal/missions/infrastructure/dynamodb/contract_store.go`,
  `contract_store_review.go`, `contract_store_list.go`,
  `contract_store_reject.go`, `contract_store_dispute.go`,
  transaction-condition helpers, `internal/missions/interface/http/errors.go`,
  and `internal/missions/composition/server.go` wiring if required.
- Result: passed. Proceed only with mapped outer GREEN/BLUE scope.

## Supplemental Gate 3-BOUNDARY — dispute write isolation passed (2026-12-04)

Independent review found that the first uniqueness-guard implementation still rewrote the whole stored contract aggregate. Before production hardening, focused RED evidence was captured:

- `evidence/t8-dispute-stale-writes-red.txt` — behavioral RED: a dispute create computed before an approval restored `PENDING_VALIDATION` after the committed `COMPLETED` verdict, and a stale create reopened another dispute from `RESOLVED` to `OPEN`.
- `evidence/t8-resolution-focused-write-red.txt` — narrow compile RED on the missing focused `SaveResolvedDispute` port required to stop generic whole-aggregate resolution writes.

The tests use real DynamoDB Local persistence and assert externally visible stored contract/dispute state. Authorized production scope was limited to `contract_store_dispute.go`, new `contract_store_dispute_resolution.go`, `internal/missions/application/dispute.go`, composition wiring if needed, and their test doubles. Result: passed.

## GREEN/BLUE and risk-gate results (2026-12-04)

- Focused dispute-write GREEN: `evidence/t8-dispute-stale-writes-green.txt`, `evidence/t8-resolution-focused-write-green.txt`, and `evidence/t8-resolution-focused-green.txt` — passed.
- Focused verdict/submit/pagination/HTTP evidence: `evidence/t5-verdict-green.txt`, `evidence/t6-submit-green.txt`, `evidence/t7-pagination-green.txt`, and `evidence/t9-http-green.txt` — passed.
- Critical public journeys:
  - submit frees active capacity but not same-definition reservation: `evidence/t16-submit-critical-e2e.txt` — passed;
  - concurrent opposite verdicts produce exactly one coherent contract/ledger outcome: `evidence/t16-verdict-race-critical-e2e.txt` — passed;
  - real-composition dispute resolution cannot be erased by re-raise: `evidence/t15-dispute-critical-e2e.txt` — passed three consecutive runs before the final helper cleanup, and the focused test passed again after that cleanup.
- Mutation gate: `evidence/mutation-results.txt` — 15/15 mutants killed, including domain duplicate check, HTTP public code, verdict fences, submit slot/state fences, pagination, dispute uniqueness/create/resolution fences, dispute revision fences, and terminal-state regression fencing.
- Initial coverage measurement before the coverage-suite restoration: `evidence/t17-coverage-suite-rerun.txt`, `evidence/t17-scoped-coverage-rerun.txt`, and `evidence/t17-coverage-measurement.txt` — project coverage 85.24% versus 84.89% baseline; affected BUG-0077 production files 94.66%; domain 92.8%, application 91.7%. This did **not** satisfy the strict global 90% project gate and triggered T-17A. Final coverage evidence is in the restoration section below.
- Static workflow contract: `bash tools/test-workflow-contract.sh` — Gateway route contract OK and workflow contract OK (`evidence/t17-scoped-coverage-rerun.txt`).
- Full deterministic validator: `bash tools/validate-sdd-change.sh` could not start locally because fixed Docker container name `hbk-missions-dynamodb-test` is already owned by another HBK worktree (`evidence/t17-sdd-validator.txt`). No container was removed. The validator's actual Go verification commands were run directly against the already running local infrastructure; final results are in `evidence/t19-final-validation.txt`.
- Final validation: `evidence/t19-final-validation.txt` — exact results for gofmt, vet, build, unit, integration, and race suites. `git diff --check` was also clean.

No merge, deployment, canonical consolidation, or archive has been performed.

## Supplemental Gate 3-BOUNDARY — inverse lost updates passed (2026-12-04)

After the first independent security/PR reviews, additional RED evidence was captured before production edits:

- `evidence/t8-aggregate-write-dispute-red.txt` — stale verdict and generic aggregate writes both committed and erased/obscured a committed dispute.
- `evidence/t6-stale-state-red.txt` — a stale pre-submit write committed and regressed stored `PENDING_VALIDATION` to `IN_PROGRESS`.

GREEN evidence: `evidence/t8-aggregate-write-dispute-green.txt` and `evidence/t6-stale-state-green.txt` both pass. The production mitigation requires every whole-aggregate contract put to match the stored `Disputes` set exactly (order-independent), plus a non-terminal write fence against stored pending-review state. The earlier `DisputeRevision` counter was removed in favor of the dispute-set fence so rows carrying disputes without a revision marker get identical protection.

## Final Gate Snapshot

Final validation is being recorded in `evidence/t19-final-validation.txt`; a sequential race rerun passed in `evidence/t19-race-sequential.txt` after an earlier concurrent-coverage run interfered with shared DynamoDB fixtures; final sequential validation passed in `evidence/t19-final-validation.txt`. Mutation gate passed with 15/15 mutants killed, including dispute revision and submit-state regression fences (`evidence/mutation-results.txt`). Independent security verification confirms the HIGH dispute-erasure and stale-submit regression fixes. Residual medium/low items are recorded in `security-review.md`; consolidation/archive/commit/PR update are intentionally pending human disposition.

## Terminal-state regression closure (2026-12-04)

RED: `evidence/t5-terminal-state-red.txt` showed a stale pending snapshot could overwrite committed `COMPLETED`. GREEN: `evidence/t5-terminal-state-green.txt` passes. Generic non-terminal writes may now overwrite only stored `ACCEPTED`/`IN_PROGRESS`; generic terminal writes may overwrite only stored non-terminal states. Final validation is `evidence/t19-final-validation.txt`.


## Terminal Regression Final Evidence

Independent security verification confirms the medium terminal-state regression is fixed and reports no new blocking/high issue. Mutation evidence now includes the terminal-state fence: 15/15 mutants killed. The pre-restoration coverage measurement after the terminal/dispute hardening was 85.24% project-wide versus 84.89% baseline; affected BUG-0077 production files were 94.66% covered before the low-finding follow-up; the current affected scope is 93.26% (636/682) (`evidence/t17-coverage-measurement.txt`). The final post-restoration measurement was recorded as 90.14% and a 90% gate pass, but that absolute measurement is superseded: it was produced with defective Go 1.27.0 coverage instrumentation. See the post-archive CI correction below (`evidence/coverage-90/measurement.txt`).

## Final Independent Reviews

- Independent security verification: prior HIGH dispute-erasure and MEDIUM stale-state regressions fixed; no new blocking/high issue.
- Independent PR review: no blocking or high-severity findings remain. Residual low items are intra-stage aggregate versioning, opaque conflict errors, and unordered-list retry noise; these match `security-review.md` and require explicit human disposition but are non-blocking.
- Final sequential validation passed: gofmt, vet, build, all unit tests, all integration tests, and all race-enabled suites (`evidence/t19-final-validation.txt`).


## Supplementary independent reviews after coverage restoration

Independent security and PR follow-up reviews of the coverage/CI/test-infrastructure delta both report no blocking, high, or medium findings. They verified that the coverage increase is legitimate activation of the dormant tagged behavior suite rather than padding, that the coverage gate cannot pass on an empty scope, that traceability now includes the previously missing IDs, and that preview seeding uses loopback validation plus forced test credentials.

The follow-up low findings were then fixed: preview env handling is allowlist-based and endpoint validation is shared; the API error vocabulary was regenerated from `PublicCode`; verdict fence conflicts now distinguish `CONTRACT_STATE_INVALID` from `CONTRACT_NOT_PENDING_VALIDATION`; dispute projection is deterministic and resolution retries once across list reordering; fixed Docker container names were removed; and the SDD policy timeout was raised to 30 minutes. Residual low items still requiring explicit human disposition before consolidation:

- intra-stage aggregate writes still have the previously documented versioning limits;
- some rare generic-write conflicts may still surface as wrapped infrastructure errors rather than dedicated public codes.


## Coverage gate restoration (2026-12-04)

The 85.24% measurement exposed that many already-written behavior tests were dormant behind the `integration` build tag while CI and the validator ran only the untagged partial integration suite. The fix restores that existing evidence rather than duplicating it.

RED evidence:

- `evidence/coverage-90/workflow-contract-red.txt` — after the workflow contract was tightened to require `go test -tags=integration -p=1 ./tests/integration/...`, it failed because CI still ran the partial untagged command.
- `evidence/coverage-90/mid-season-preview.log` — after the tagged suite became self-contained, the dedicated mid-season preview script failed on an already-existing `hbk-users` table, exposing an ordering/interaction defect.

GREEN/final evidence:

- `evidence/coverage-90/workflow-contract-green.txt` — workflow contract passes with the tagged integration command in CI.
- `evidence/coverage-90/integration-tags.log` — `go test -tags=integration -p=1 ./tests/integration/...` passes all integration packages.
- `evidence/coverage-90/race-tags.log` — `go test -race -count=1 -tags=integration -p=1 ./tests/unit/... ./tests/integration/...` passes all unit and integration packages without cache.
- `evidence/coverage-90/suite.log` and `coverage-project.out` — full tagged unit+integration coverage run passes.
- `evidence/coverage-90/measurement.txt` — block-wise unique-statement measurement: **project 90.14% (4669/5180), domain 95.66%, application 93.13%, DynamoDB 88.76%; required project gate >=90%: PASS — SUPERSEDED on 2026-12-05 because Go 1.27.0 coverage defect golang/go#80974 inflated this measurement; see the CI correction below**.
- `evidence/coverage-90/validator-coverage-check.log` — the exact Python coverage-gate logic embedded in `tools/validate-sdd-change.sh` reproduced the 90.14% pass; this result is likewise superseded by the Go 1.27.0 instrumentation defect.
- `evidence/coverage-90/static-unit-validation.log` — gofmt, `go vet -tags=integration ./...`, build, unit tests, Python seed unit tests, and workflow contract all pass.
- `evidence/coverage-90/final-validation-summary.txt` — consolidated exit-code summary for static, tagged integration, uncached tagged race, coverage, and preview-script validation.
- `evidence/coverage-90/mid-season-preview-green.log` — the idempotent mid-season preview regression passes after the `hbk-users` setup fix.

Test-infrastructure changes for this gate are limited to activating the existing tagged behavior suite in CI/validation, making the two preview tests self-contained against `DYNAMODB_TEST_ENDPOINT`/`localhost:18000` through the shared `testsupport/preview` seeding helper, using package-specific preview tables, scrubbing ambient AWS profile/session variables for the seed subprocess, making the preview script tolerant of an existing correctly scoped users fixture, adding a small SNS client initialization behavior test, and making empty coverage scopes fail the validator gate. No production behavior or public contract changed in T-17A.

The full validator shell script still cannot be run end-to-end locally because the fixed Docker container names are owned by another HBK worktree; no container was removed. Its exact Go validation commands were run directly and are recorded above. In CI, where the fixture namespace is fresh, the validator starts the compose stack itself.

## Dispute-set fence replaces DisputeRevision (2026-12-05)

Human review rejected documenting pre-change rows as a legacy exception ("why we have legacy rows?, dont leave legacy code or things"). `Disputes` already existed on `staging`, so stored rows can carry disputes with no revision marker. Rather than accept a caveat, the revision counter was removed entirely: every whole-aggregate contract put (`Save`, `SaveApproved`, `SaveRejected`, `SaveDeparture`) now requires the stored `Disputes` list to equal exactly the candidate snapshot's dispute set — order-independent size plus a `contains` match per serialized dispute entry. This fences pre-existing dispute rows identically, needs no migration, and additionally prevents any generic `Save` from silently mutating disputes outside the focused dispute writers.

Evidence:

- `evidence/dispute-set-fence/suite.log` — full tagged unit+integration coverage run passes.
- `evidence/dispute-set-fence/race.log` — uncached race-enabled unit+integration suite.
- `evidence/dispute-set-fence/measurement.txt` — project coverage 90.30% (4663/5164), domain 95.65%, application 93.13%, DynamoDB 89.22%; project gate >=90%: PASS — SUPERSEDED on 2026-12-05 because Go 1.27.0 coverage defect golang/go#80974 inflated this measurement; see the CI correction below.
- `evidence/mutation-results.txt` — 15/15 mutants killed; the two dispute fence mutants were rewritten for the dispute-set condition (`aggregate-write-dispute-set-fence`, `verdict-dispute-set-fence`).
- `contract_disputes_test.go` now commits disputes through `SaveNewDispute`/`SaveResolvedDispute`; `contract_dispute_immutability_test.go` resolves through `SaveResolvedDispute`, matching the production writer ports.

## Post-archive CI coverage correction (2026-12-05)

GitHub Actions run `47534962890` correctly failed the `SDD policy` job at
project coverage **89.10% (4072/4570)**, below the required 90%. Investigation
showed that the earlier local `90.14%`/`90.30%` evidence had been produced with
Go 1.27.0, which is affected by golang/go#80974: split coverage blocks repeat
statement counts and inflate coverage. Go 1.26.x and patched Go 1.27.4 agree on
the corrected 4570-statement scope, so the CI failure was legitimate rather
than a test or environment flake.

Approved correction scope: no production service behavior change; pin the
corrected toolchain and add focused public-boundary characterization tests.
`go.mod` now pins **Go 1.27.4**, and `tools/test-workflow-contract.sh` rejects
unpatched coverage-toolchain drift. RED evidence:
`evidence/ci-coverage-remediation/toolchain-contract-red.txt`; GREEN evidence:
`evidence/ci-coverage-remediation/toolchain-contract-green.txt`.

Added boundary evidence covers dispute listing success/forbidden/not-found,
dispute raise malformed JSON/outsider/not-found, dispute resolve
forbidden/not-found, missing caller identity, approval malformed verdict JSON,
incomplete rejected-unit references, missing contract, and transition missing
identity. Focused command:
`GOTOOLCHAIN=go1.27.4 go test ./tests/integration/http -run 'Test(Dispute|ContractReview)' -count=1 -v` — PASS
(`evidence/ci-coverage-remediation/focused-boundary-tests.log`).

Coverage probe before the full rerun: the focused tests cover 47 additional
corrected statements; block-wise estimate **90.13% (4119/4570)** versus
**89.10% (4072/4570)** before remediation. `interface/http/dispute.go` improved
from 30/60 to 60/60 and `interface/http/contract_lifecycle.go` from 36/50 to
49/50 (`evidence/ci-coverage-remediation/coverage-probe.txt`). Final full
validator evidence: PASS, project coverage **90.11% (4118/4570)** with unit,
tagged integration, race, vet, and formatting green (`evidence/ci-coverage-remediation/validator-summary.txt`).

Security impact: scoped CI/toolchain review only; `security_role: none`. The
workflow keeps `contents: read` and `persist-credentials: false`; the pin adds
no credentials, deployment permission, secret, or runtime trust-boundary
change. Go toolchain resolution uses the upstream Go toolchain mechanism.

Independent final reviews of the remediation diff both report no blocking, high, or medium findings. Security review confirmed no production, workflow, IAM, dependency, credential, or trust-boundary regression. PR review confirmed the tests characterize real boundary behavior, `internal/` is untouched, and evidence is coherent. Their low documentation/test-setup observations were corrected before finalization (`evidence/ci-coverage-remediation/independent-reviews.txt`).
