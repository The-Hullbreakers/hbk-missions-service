---
change_id: BUG-0082
artifact: verification
status: complete
updated: 2026-12-06
---

# Verification — BUG-0082

## Executed checks

| Check | Command | Result |
| --- | --- | --- |
| Build | `go build ./...` | pass |
| Vet | `go vet -tags=integration ./...` (via validate script) | pass |
| Format | `gofmt -l` (via validate script) | clean |
| Unit | `go test ./tests/unit/...` | pass |
| Integration | `go test -tags=integration -p=1 ./tests/integration/...` | pass |
| Race | `go test -race -tags=integration -p=1 ./tests/unit/... ./tests/integration/...` | pass |
| Coverage | project 90.00% (4437/4930); domain 95.11%; application 92.02% | pass (>= 90%) |
| SDD validation | `tools/validate-sdd-change.sh` (DYNAMODB_TEST_PORT=18082 S3_TEST_PORT=14567) | **SDD validation passed** |
| File size | all touched files < 150 physical lines | pass |

## RED evidence

See `evidence/test-evidence.txt`. All four findings reproduced before the
fix: lost retraction records (3 domain tests), DynamoDB 100-action
`ValidationException` on 49-credit approval, `EVIDENCE_MEDIA_INVALID` from
a stranded marker on a removed credit, and `EVIDENCE_MEDIA_INVALID`
masking `ErrContractWriteConflict` on a combined cancellation.

## Mutation gate (scoped `-overlay` probes, repo practice)

L2 non-trivial fence/filter logic — 4/4 mutants killed:

- m1 `retractionMarkerChecks` includes removed credits → killed by
  `TestContractStore_StrandedMarkerDoesNotBlockSubmitOrReplace`.
- m2 `Reject` drops flag-only retraction migration → killed by
  `TestReject_PreservesFlagOnlyRetraction`.
- m3 marker classification before write-range → killed by
  `TestContractStore_WriteConflictOutranksStrandedMarker`.
- m4 `saveAdjudicated` re-enables marker checks → killed by
  `TestContractStore_SaveApprovedCommits49DistinctEvidenceCredits`.

## Independent reviews

- **portfolio-security**: PASS — no Critical/High/Medium findings.
  Residual notes recorded below.
- **portfolio-pr-reviewer**: PASS with findings — no Critical/High. One
  Medium (approval transaction still caps at ~96 staged credits; spec
  wording narrowed and residual recorded) and two Lows (mutation evidence
  — now recorded above; stale comments — fixed).

## Security-gate residual notes (accepted)

- Contracts adjudicated by a *pre-fix* verdict that dropped a flag-only
  removed credit may already have lost the retraction record; a one-time
  audit of live `evidence/*` objects vs `RetractedEvidence`/ledger `Removed`
  flags is recommended if production data predates BUG-0081. Not fixable in
  code.
- `saveAdjudicated` relies on the unstaged-deletion protocol's consistent
  re-read invariant; a composition-time assertion of the consistent reader
  is a possible hardening follow-up.
- The 100-action ceiling still exists on the staging path for >~97 distinct
  live-media credits, and on the approval path for >~96 staged credits
  (pre-existing single-transaction design; batching is a follow-up).

## Mutation / E2E gates

- Mutation: 4/4 scoped `-overlay` mutants killed (see above).
- E2E: no new public journey; the composition evidence-remove/replace
  journeys already cover removal → submit at the boundary, and the new
  DynamoDB-integration regressions cover the fixed transaction behavior.
