---
change_id: CHG-0078
artifact: tasks
status: implemented
updated: 2026-12-05
---

# Tasks — Member evidence readback on own staged credits

- [x] Gate 1 — complete plan, spec delta, tests, mapped production scope
      and verification approved by user in main Devin session 2026-12-05
      (portfolio plan); Wave 1 producer wave in
      `hbk-missions-service-chg-0078` on
      `feature/CHG-0078-member-evidence-readback`; no commits, pushes,
      merges, deploys, or PRs.
- [x] Active delta artifacts written (change.md, delta.md, design.md,
      tasks.md) — Gate 2. L3; `canonical_action: modify`,
      `change_action: create_delta`, canonical path
      `specs/capabilities/mission-contract-fulfillment/spec.md`
      (MODIFIED REQ-MCF-007/016/022 + HTTP contract lines).
- [x] RED — domain (TEST-0078-DOM-001):
      `go test ./tests/unit/missions/domain/ -run TestCanReadOwnEvidence -v`
      fails at build — `contract.CanReadOwnEvidence undefined` (8 call sites
      in `contract_evidence_readback_test.go`).
- [x] RED — application (TEST-0078-APP-001):
      `go test ./tests/unit/missions/application/ -run TestRequestEvidenceReadHandler -v`
      fails behaviorally — `MemberReadsOwnStagedMedia`
      (`ErrCallerNotAuthorized` instead of a grant),
      `MemberForeignURIRejected` and `MemberMissingObjectRejected`
      (`ErrCallerNotAuthorized` instead of `ErrEvidenceMediaInvalid`).
- [x] RED — boundary (TEST-0078-HTTP-001):
      `go test ./tests/integration/http/ -run 'TestMediaURLEndpoint|TestContractDetail' -v`
      fails — `TestContractDetail_MemberGetsMinimizedDetail` (member
      `media_uri` empty), `TestMediaURLEndpoint_MemberReadsOwnStagedMedia`
      (403 vs 200), `TestMediaURLEndpoint_MemberForeignURIRejected`
      (403 vs 422).
- [x] RED — composition E2E:
      `DYNAMODB_TEST_ENDPOINT=http://localhost:18478 go test -p=1
      ./tests/integration/composition/ -run TestEvidenceMediaJourney_EndToEnd -v`
      fails — member own evidence `media-url` 403 vs 200.
- [x] Gate 3 — scoped technical check on recorded RED before GREEN:
      `bash tools/test-workflow-contract.sh` → "Workflow contract OK";
      `bash tools/tests/gateway-route-contract.test.sh` →
      "Gateway route contract OK"; `gofmt -l` clean.
- [x] GREEN — domain `MissionContract.CanReadOwnEvidence` (terminal-state
      guard + `CanSubmitEvidence` + pending credit under the contract's
      credit recipient); application `RequestEvidenceReadHandler` widened
      (reviewer or active member → prefix validation → member
      staged-credit gate → existence → presign); member projection keeps
      `media_uri` on caller-scoped credits. Scoped runs green:
      `go test ./tests/unit/missions/domain -run TestCanReadOwnEvidence`,
      `go test ./tests/unit/missions/application -run TestRequestEvidenceReadHandler`,
      `go test ./tests/integration/http -run 'TestMediaURLEndpoint|TestContractDetail'`,
      composition `TestEvidenceMediaJourney_EndToEnd`.
- [x] BLUE — comments updated (`request_evidence_read.go`,
      `evidence_read.go`, `contract_detail_member.go`); Clean Architecture
      direction preserved (recipient/pending rule in domain, orchestration
      in application, projection in interface); added
      `TestRequestEvidenceReadHandler_MemberDeniedUnstagedPhantom` to pin
      the no-existence-oracle ordering.
- [x] Full verification — `go build ./...` clean;
      `go test ./tests/unit/...` all packages ok;
      `DYNAMODB_TEST_ENDPOINT=http://localhost:18478
      S3_TEST_ENDPOINT=http://localhost:14678 go test -p=1
      ./tests/integration/...` all packages ok (and the
      `-tags=integration` superset run equally green). Isolated local infra:
      compose project `chg0078-test`, DynamoDB local on **18478**,
      LocalStack S3 on **14678** (avoiding 18000/18196/14597/18199 reserved
      by parallel sessions); torn down after the run.
- [x] Risk-selected verification —
      race: `go test -race -tags=integration -p=1 ./tests/unit/...
      ./tests/integration/...` all packages ok;
      coverage (validation-script computation): project 90.14% ≥ 90%,
      touched code `Handle` 100%, `CanReadOwnEvidence` 90%,
      `memberContractDetail` 100%;
      mutation probes via `go test -overlay` on temp mutated copies —
      mutant removing the member staged-credit gate killed by
      `MemberDenied`, `MemberDeniedUnstagedPhantom`,
      `MemberDeniedTeammateMedia`, `MemberDeniedAfterAdjudication`;
      mutant reordering `Exists` before the staged gate killed by
      `MemberDeniedUnstagedPhantom`; mutant restoring the `media_uri`
      strip killed by `TestContractDetail_MemberGetsMinimizedDetail`;
      mutant dropping the recipient check killed by
      `TestCanReadOwnEvidence_TeammateRecipientDenied` and
      `TestRequestEvidenceReadHandler_MemberDeniedTeammateMedia`.
      `go vet -tags=integration` clean; `git diff --check` clean.
- [x] Follow-up — trust boundary narrowed to solo-only member readback
      (user decision in main Devin session 2026-12-05 after security
      review): `CanReadOwnEvidence` now requires
      `credit.RecipientID == identity.PlayerID()`; team contracts deny
      member readback entirely (credits accrue to the team recipient,
      `MeritCredit` has no submitter). RED before fix:
      `TestCanReadOwnEvidence_TeamMemberDeniedTeamCredit`,
      `TestRequestEvidenceReadHandler_TeamMemberDeniedTeamMedia`,
      `TestMediaURLEndpoint_TeamMemberDeniedTeamMedia` and E2E
      `TestEvidenceMediaJourney_TeamMemberDeniedReadback` all failed
      (team member granted 200); after the domain change all pass.
      Fabricated solo "teammate" cases renamed to foreign-recipient
      semantics and kept as defense-in-depth; real team-contract cases
      added at unit, boundary and composition levels.
- [ ] Security review — `portfolio-security` review requested via the main
      session (authorization boundary changed on a public route).
- [ ] Final human review via `/common-sdd-verify-spec`; canonical
      consolidation, `specs/index.md` update and archive follow approval
      (owned by the main session).
