---
change_id: BUG-0073-missing-my-standing-gateway-route
artifact: tasks
status: implemented
updated: 2026-12-03
---

# Tasks — Caller-standing Gateway route

| ID | Task | work_type | Status | Wave |
| --- | --- | --- | --- | --- |
| T-0073-001 | Write L2 active delta artifacts | sdd-evidence | done | spec |
| T-0073-002 | Add `TEST-STG-MY-STANDING-ROUTE-001` and prove template RED | boundary-test | done | boundary |
| T-0073-003 | Add `MissionsMyStandingRoute` to `template.yaml` | deployment-template | done | boundary |
| T-0073-004 | Run GREEN, focused handler checks, `sam validate`, diff check | verification | done | verify |
| T-0073-005 | Run final documentation, cleanup, security, and human review gates | final-gate | done | final |

## Requirement to Test to Production Map

- **REQ-SCC-015** → `TEST-STG-MY-STANDING-ROUTE-001` →
  `template.yaml` `MissionsMyStandingRoute` → existing
  `internal/missions/interface/http/get_my_standing.go` and
  `internal/missions/application/get_my_standing.go`.

## Gates

- Gate 1 plan approval: approved 2026-12-03.
- Gate 3-BOUNDARY: passed 2026-12-03 — `bash tools/test-workflow-contract.sh`
  failed with `CONTRACT FAIL: template missing my-standing GET route or shared
  integration`; the static `sed`/`grep` check exercises only `template.yaml`,
  no AWS calls, and no production file changed before RED.
- GREEN: `bash tools/test-workflow-contract.sh` → `Workflow contract OK`;
  `bash tools/tests/test-workflow-contract.test.sh` → `Workflow contract OK`;
  `/Users/chiro/Projects/agent-rules/tools/validate-sdd-change.sh --files
  /tmp/bug-0073-changed-files.txt --risk L2 --root
  /Users/chiro/Projects/HBK/hbk-missions-service-bug-0073` → `PASS: SDD
  structural evidence for risk L2`;
  `go test ./tests/unit/missions/application -run 'GetMyStanding' -count=1` →
  pass; `go test ./tests/integration/http -run 'GetMyStanding|MyStanding'
  -count=1` → pass; `go test ./tests/unit/missions/... -count=1` → pass;
  `go test ./tests/integration/http -count=1` → pass;
  `sam validate --template-file template.yaml --region us-east-2` → valid SAM
  template; `sam build --template-file template.yaml` → build succeeded;
  `git diff --check` → clean.
- Local deployment gate: `PORT=18099 DYNAMODB_ENDPOINT=http://localhost:18090
  DYNAMODB_TABLE=hbk-missions-bug-0073-local AWS_REGION=us-east-1
  AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test go run
  ./cmd/hbk-missions-service` → `/readyz` returned `200 {"status":"ready"}`;
  unauthenticated `GET
  /api/v1/missions/seasons/preview-mid-season/leaderboards/PVP_FPS/me?track=INDIVIDUAL`
  returned `401 {"code":"UNAUTHORIZED"}`, matching the parent leaderboard
  route, while an unknown route returned `404`; the local process was stopped.
  The API Gateway route mapping itself is covered by
  `TEST-STG-MY-STANDING-ROUTE-001` because this template attaches routes to
  the imported shared API rather than a locally deployable API resource.
- Full repository gate: `DOCKER_HOST=unix:///tmp/devin-bug-0073-no-docker.sock
  DYNAMODB_TEST_ENDPOINT=http://localhost:18090
  S3_TEST_ENDPOINT=http://localhost:14590 AWS_ACCESS_KEY_ID=test
  AWS_SECRET_ACCESS_KEY=test AWS_REGION=us-east-1 bash
  tools/validate-sdd-change.sh` → `SDD validation passed` (gofmt clean, `go
  vet ./...` clean, unit/integration/race suites green, coverage reports:
  domain 92.8%, application 91.8%, infrastructure/dynamodb 72.3%). The
  script's compose bootstrap was bypassed because fixed container names are
  already owned by another session; this change used reserved isolated
  containers `hbk-bug-0073-dynamodb` (`127.0.0.1:18090`) and
  `hbk-bug-0073-s3` (`127.0.0.1:14590`).
- BLUE: no behavior-preserving cleanup required; the change is one additive
  declarative route resource and one static contract assertion. No Go/domain
  value-object decision applies.
- Documentation: no documentation change required; canonical spec and API
  contract already document REQ-SCC-015, and this repair only aligns deployed
  Gateway wiring with them.
- Clean-up: reviewed `template.yaml`, `tools/test-workflow-contract.sh`,
  `tools/tests/test-workflow-contract.test.sh`, and the four change
  artifacts. `template.yaml` is a pre-existing declarative
  SAM file above the 150-line guideline; the six-line additive route does not
  introduce a new responsibility or justify splitting the template. No
  actionable quality findings.
- Coverage: `coverage_scope: none` — no Go/application production code
  changed; the changed deployment mapping is covered by the static boundary
  contract and existing handler tests.
- Mutation: `mutation_scope: none` — no non-trivial business logic changed;
  the diff is a declarative route key plus static template assertion.
- Security: passed independent `portfolio-security` review 2026-12-03 — no
  findings; the route reuses the shared Lambda integration and existing Go
  `auth.Authenticate`, exposes no new data beyond the authenticated sibling
  leaderboard contract, requires no IAM/CORS/secret changes, and cannot
  shadow the parent leaderboard route. Informational only: the static test
  mirrors existing route-contract limitations, and broader template↔mux
  route drift remains an explicit non-goal/follow-up audit.
- PR/diff review: passed independent `portfolio-pr-reviewer` review
  2026-12-03, including follow-up review of the validator-recognized test
  wrapper — no blocking findings; residual risks are the declared
  template↔mux drift follow-up, shared-gateway deploy conflict behavior,
  and post-deploy live verification.
- Final human review: approved 2026-12-03; archive target is
  `specs/changes/archive/2026/BUG-0073-missing-my-standing-gateway-route/`.
