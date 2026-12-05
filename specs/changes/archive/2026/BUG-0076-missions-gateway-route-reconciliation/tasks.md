---
change_id: BUG-0076-missions-gateway-route-reconciliation
artifact: tasks
status: implemented
updated: 2026-12-04
---

# Tasks — Reconcile documented missions Gateway routes

| ID | Task | work_type | Status | Wave |
| --- | --- | --- | --- | --- |
| T-0076-001 | Write L2 active delta artifacts | sdd-evidence | done | spec |
| T-0076-002 | Add `TEST-STG-MISSIONS-GATEWAY-ROUTES-001` and prove template RED | boundary-test | done | boundary |
| T-0076-003 | Add 16 documented route resources to `template.yaml` | deployment-template | done | boundary |
| T-0076-004 | Run GREEN, focused handler checks, local startup, SAM, and diff checks | verification | done | verify |
| T-0076-005 | Run documentation, cleanup, coverage, security, PR, and final review gates | final-gate | done | final |

## Requirement to Test to Production Map

- Existing canonical mission-board, mission-contract-fulfillment, and
  seasonal-category-competition route requirements →
  `TEST-STG-MISSIONS-GATEWAY-ROUTES-001` → `template.yaml` additive
  `Missions*Route` resources → existing authenticated handlers in
  `internal/missions/composition/server.go` and `internal/missions/interface/http/`.

## Gates and evidence

- Gate 1 plan approval: approved by the user on 2026-12-04 for the complete
  L2 scope, test plan, implementation boundary, verification, security/PR
  review, and final-review flow.
- Gate 3-BOUNDARY: passed 2026-12-04.
  - `behavior_partition_id`: SCN-STG-MISSIONS-GATEWAY-ROUTES.
  - `test_id`: TEST-STG-MISSIONS-GATEWAY-ROUTES-001; `test_type: contract`;
    `test_layer: composition`; boundary scope: shared API Gateway/IaC wiring.
    This is the lowest correct level because the defect is checked-in route
    wiring for an imported shared HTTP API, not Go business logic.
  - Harness/test files: `tools/tests/gateway-route-contract.test.sh` and
    CI-invoked `tools/test-workflow-contract.sh`; the unchanged recognized
    entrypoint is `tools/tests/test-workflow-contract.test.sh`. They contain
    no production behavior. The script uses explicit Arrange/Act/Assert
    sections; its one Act collects route-contract violations and Assert owns
    pass/fail.
  - Standalone RED command: `bash tools/tests/test-workflow-contract.test.sh`.
  - Actual RED at the pre-GREEN commit state: exit 1 after the then-existing
    workflow contract passed, reporting all 16 missing or invalid route
    mappings and `CONTRACT FAIL: template does not reconcile all documented
    missions Gateway routes`. Later BLUE folded the route contract into the
    CI-invoked workflow contract, so the final green output order is
    `Gateway route contract OK` followed by `Workflow contract OK`.
  - `template.yaml` diff before RED was empty; no production file changed. No
    AWS calls or mutations are performed by the static contract.
  - Prior domain/application gates: `not_affected`; no business-rule or
    use-case behavior changes. Manual QA is supplemental only.
  - Mapped production file unlocked for GREEN: `template.yaml` only.
- GREEN: `template.yaml` adds exactly the 16 approved additive route resources,
  each with `Type: AWS::ApiGatewayV2::Route`, `<<: *RouteProps`, and the exact
  documented RouteKey. `bash tools/tests/test-workflow-contract.test.sh` →
  pass (`Gateway route contract OK`, `Workflow contract OK`). A mux/template
  inventory script confirmed zero implemented mux routes missing from the SAM
  template; the only inverse mismatch is the excluded pre-existing healthz
  path mismatch.
- Focused existing evidence: `go test ./tests/unit/missions/... -run
  'StartContract|SubmitContract|LeaveContract|AbandonContract|ContractDetail|GetOffer|ReviewQueue|StandingsHistory|ActiveLimit|Invitation|Dispute|Approve|Reject'
  -count=1` → pass in application/domain/dynamodb/session/http packages;
  `go test ./tests/integration/http -run '<same>' -count=1` → pass.
- BLUE: behavior-preserving formatting added blank lines between route
  resources. After security review finding L-1, the route contract was folded
  into the existing CI-invoked `tools/test-workflow-contract.sh`; compacting
  two repetitive require groups kept that script below the `<150` maintained
  line limit. Following PR review, the contract was strengthened from a
  hand-maintained one-way allowlist into a bidirectional mux/template `/api`
  inventory check with one explicit healthz exception. A temporary copy with
  `MissionsStartContractRoute` removed still failed for both the invalid exact
  block and the missing mux route. Follow-up review found the duplicate check
  was dead because it read pre-deduplicated lines; the final contract inspects
  unsorted template route lines and also recognizes `/api` registrations made
  through `mux.HandleFunc`. Temporary in-tree copies proved duplicate routes
  and mux/template drift are detected. No behavior changed. Value Object decision: `not_applicable`
  because no domain primitive or business invariant changed. Clean
  Architecture/SOLID/CQRS: no Go production, ports, adapters, handlers, or
  business responsibilities changed.
- Line inventory after BLUE: `template.yaml` 462 lines (pre-existing
  declarative SAM template above the guideline; the six-line additive route
  pattern does not create a new responsibility and splitting it is outside this
  defect repair, consistent with the BUG-0073 exception), workflow contract
  147, gateway route contract 105, recognized wrapper unchanged at 6.
- Local deployment gate: reserved isolated resources in the agent registry;
  started `hbk-bug-0076-dynamodb` on `127.0.0.1:18196` and `hbk-bug-0076-s3`
  on `127.0.0.1:14597`. `PORT=18199 DYNAMODB_ENDPOINT=http://localhost:18196
  DYNAMODB_TABLE=hbk-missions-bug-0076-local AWS_REGION=us-east-1
  AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test SCHEDULER_TICK_MINUTES=60
  go run ./cmd/hbk-missions-service` started successfully; `/readyz` returned
  `200 {"status":"ready"}`. Unauthenticated probes of all 16 reconciled paths
  returned service `401`, not unknown-route `404`. The process was stopped.
  User testing can repeat the same command and probe any listed route.
- SAM/build: `sam validate --template-file template.yaml --region us-east-2` →
  valid; `sam build --template-file template.yaml` → build succeeded.
  `sam validate --lint` fails only with the pre-existing W1030
  `SharedEventsTopicArn` warning; the same command and failure were reproduced
  against the unmodified `origin/staging` template.
- Full repository gate: `DOCKER_HOST=unix:///tmp/bug-0076-no-docker.sock
  DYNAMODB_TEST_ENDPOINT=http://localhost:18196
  S3_TEST_ENDPOINT=http://localhost:14597 AWS_ACCESS_KEY_ID=test
  AWS_SECRET_ACCESS_KEY=test AWS_REGION=us-east-1 bash
  tools/validate-sdd-change.sh` → `SDD validation passed` (gofmt clean, `go
  vet ./...` clean, unit/integration/race suites green). The fake Docker host
  only bypassed the script's fixed compose ownership; isolated containers
  supplied the real resources.
- SDD structure: `/Users/chiro/Projects/agent-rules/tools/validate-sdd-change.sh
  --files /tmp/bug-0076-changed-files.txt --risk L2 --root
  /Users/chiro/Projects/HBK/hbk-missions-service-bug-0076` → `PASS: SDD
  structural evidence for risk L2` before final evidence convergence.
- Documentation gate: inspected canonical mission-board,
  mission-contract-fulfillment, seasonal-category-competition specs plus
  `docs/API-CONTRACT.md` and `docs/API-GUIDE-FRONTEND.md`. Result: no project
  documentation change; the durable contracts already document these routes,
  and this repair only aligns deployed wiring. README remains accurate.
- Coverage gate: `coverage_scope: none` for the changed behavior because no Go
  production/business logic changed. Informational repository-native coverage
  from the full validator remains domain 92.8%, application 91.7%, DynamoDB
  infrastructure 72.3%, with no affected Go regression.
- Mutation gate: `mutation_scope: none`; the diff is declarative route wiring
  and shell contract assertions, not non-trivial business logic.
- Cleanup gate: reviewed the complete diff and adjacent owners. No speculative
  abstraction, dead branch, provider leakage, repository-shaped port, hidden
  side effect, or behavior change found. `bash -n` passes for changed shell
  scripts; `git diff --check` is clean. Shellcheck, gitleaks, checkov, and
  cfn-lint are unavailable locally; manual secret scan found no secrets.
- Security gate: independent `portfolio-security` final confirmation found
  no security blockers and confirmed every added route is authenticated,
  role-gated where applicable, and free of route shadowing. Security role:
  `resource-server`. L-1 CI wiring is resolved by folding the route contract
  into the CI-invoked workflow contract. Residual low caveats: shared Gateway
  authorizer defense-in-depth, pre-existing cookie/CSRF dependence, excluded
  healthz mismatch, and the fact that wiring parity does not itself prove a
  future handler keeps its authentication wrapper.
- PR/diff review: independent `portfolio-pr-reviewer` found no blocking
  findings. It verified all route keys, completeness, wiring, matching, RED
  consistency, shell portability, and rollback. Non-blocking findings were
  resolved or recorded: artifact drift is corrected in this convergence; the
  require-loop compaction is intentional line-limit cleanup; the contract is
  now bidirectional and duplicate-aware after inspecting unsorted template route lines;
  authenticated post-deploy smoke is residual deployment verification; `specs/index.md` is updated only during
  final consolidation. The reviewer accidentally triggered a local compose
  name conflict while probing validation but modified no repository files.
- Final human review: approved 2026-12-04; archive target is
  `specs/changes/archive/2026/BUG-0076-missions-gateway-route-reconciliation/`.
