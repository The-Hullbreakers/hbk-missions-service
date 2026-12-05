---
change_id: CHG-0078
artifact: verification
status: implemented
updated: 2026-12-05
---

# Verification — CHG-0078 Member evidence readback

Status: implementation complete and verified on
`feature/CHG-0078-member-evidence-readback` in the dedicated worktree
`hbk-missions-service-chg-0078` (base `origin/staging` @ `51bbd1c`,
uncommitted working diff). Final human approval for the complete project
result was given in the main Devin session on 2026-12-05; consolidation and
archive proceed on that approval.

## Trust boundary (decided)

**Solo-only member readback** — user approved in main Devin session
2026-12-05 after security review. `MissionContract.CanReadOwnEvidence`
requires `credit.RecipientID == identity.PlayerID()`: only credits staged
under the caller's own player recipient qualify, so team contracts deny
member readback entirely (their credits accrue to the team recipient and
`MeritCredit` records no submitter). This matches the member contract-detail
projection's `RecipientID == playerID` filter, keeping grant authorization
consistent with the discovery surface.

## Executed commands and results

Evidence captures live under `evidence/`.

| Gate | Command | Result |
| --- | --- | --- |
| RED domain | `go test ./tests/unit/missions/domain/ -run TestCanReadOwnEvidence -v` | Build RED: `contract.CanReadOwnEvidence undefined` (8 call sites) |
| RED application | `go test ./tests/unit/missions/application/ -run TestRequestEvidenceReadHandler -v` | `MemberReadsOwnStagedMedia`, `MemberForeignURIRejected`, `MemberMissingObjectRejected` FAIL (`ErrCallerNotAuthorized` vs grant/`ErrEvidenceMediaInvalid`) |
| RED boundary | `go test ./tests/integration/http/ -run 'TestMediaURLEndpoint\|TestContractDetail' -v` | `MemberGetsMinimizedDetail` (media_uri `""`), `MemberReadsOwnStagedMedia` (403 vs 200), `MemberForeignURIRejected` (403 vs 422) FAIL |
| RED composition | `DYNAMODB_TEST_ENDPOINT=http://localhost:18478 go test -p=1 ./tests/integration/composition/ -run TestEvidenceMediaJourney_EndToEnd -v` | member own-evidence media-url 403 vs 200 FAIL |
| Gate 3 | `bash tools/test-workflow-contract.sh`; `bash tools/tests/gateway-route-contract.test.sh`; `bash tools/tests/test-workflow-contract.test.sh` | "Workflow contract OK", "Gateway route contract OK" (`evidence/sdd-validation.txt`) |
| GREEN/BLUE scoped | domain `TestCanReadOwnEvidence` 8/8; application `TestRequestEvidenceReadHandler` 15/15; boundary `TestMediaURLEndpoint\|TestContractDetail` 14/14; composition `TestEvidenceMediaJourney_*` 2/2 | all PASS |
| Solo-only follow-up RED | team-denial tests before the boundary narrowing | `TeamMemberDeniedTeamCredit`, `TeamMemberDeniedTeamMedia` (app + http), `TestEvidenceMediaJourney_TeamMemberDeniedReadback` all FAIL (team member granted) |
| Solo-only GREEN | same after `credit.RecipientID == identity.PlayerID()` | all PASS |
| Unit regression | `go test -count=1 ./tests/unit/...` | 5/5 packages PASS (`evidence/unit-tests.txt`) |
| Integration regression | `DYNAMODB_TEST_ENDPOINT=http://localhost:18478 S3_TEST_ENDPOINT=http://localhost:14678 go test -count=1 -p=1 ./tests/integration/...` | all packages PASS (`evidence/integration-tests.txt`) |
| Tagged integration | same with `-tags=integration` | all packages PASS (`evidence/integration-tests-tagged.txt`) |
| Race | same endpoints, `go test -count=1 -race -tags=integration -p=1 ./tests/unit/... ./tests/integration/...` | all packages PASS (`evidence/race.txt`) |
| Coverage | `-coverpkg=./internal/...` over unit + tagged integration | project **90.17%** ≥ 90; domain 95.50%, application 93.41%; touched code `Handle` 100%, `CanReadOwnEvidence` 100%, `memberContractDetail` 100% (`evidence/coverage.txt`) |
| Mutation | `go test -overlay` on temp mutated copies (worktree untouched) | 4 mutants, all killed (`evidence/mutation-results.txt`): no staged-credit gate → 5 kills; `Exists`-before-gate oracle → `MemberDeniedUnstagedPhantom`; `media_uri` strip → `MemberGetsMinimizedDetail`; recipient check dropped → `ForeignRecipientDenied` + `TeamMemberDenied` (domain + app) |
| Hygiene | `gofmt -l .`; `go vet -tags=integration ./...`; `git diff --check`; `go build ./...` | all clean (`evidence/hygiene-build.txt`) |

## Live E2E (main Devin session)

Recorded from the final-review run in the main session: `sam local
start-api` on port **3106** with a mock OIDC issuer plus real DynamoDB Local
and LocalStack S3 executed the authenticated journey end to end — member
contract detail returns the caller's own `pending_credits` WITH `media_uri`;
`POST .../evidence/media-url` returns `200 {download_url}` for the member's
own staged media and the presigned GET downloads the stored bytes;
denials verified: media not staged to the member and all team-staged media
`403`, unknown/foreign `media_uri` `422 EVIDENCE_MEDIA_INVALID`.

## Independent reviews (main Devin session)

- `portfolio-security` — authorization boundary reviewed; outcome drove the
  user-approved **solo-only** decision recorded above and implemented in
  `CanReadOwnEvidence` (no member grant on team contracts; grant gate runs
  before `Exists`, so members cannot probe object existence).
- `portfolio-pr-reviewer` — diff reviewed; test-naming findings fixed by
  renaming fabricated solo "teammate" cases to foreign-recipient semantics
  and adding real team-contract denial cases at unit, boundary and
  composition levels.

## Honest limits

- The SAM-local run and the independent reviews were executed/recorded in
  the main Devin session; this worktree records their outcomes, not fresh
  captures.
- Local infra used isolated compose project `chg0078-test` (DynamoDB Local
  :18478, LocalStack S3 :14678) to avoid ports reserved by parallel
  sessions; torn down after the runs.
- Per-test DynamoDB tables are intentionally left in DynamoDB Local per the
  repository's standing test-table cleanup policy.
