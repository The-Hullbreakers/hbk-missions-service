# CHG-0070 - Sequential tasks

One owner, no parallel tracks. Every task records actual result and
the next action before moving to the next wave.

| Task - outcome | Owner / wave / dependency | RED and verification | Next |
| --- | --- | --- | --- |
| T-0070-001 - Specify ranked messages and recap publication | Lead / 1 / approved plan | This active delta; REQ-SCC-004/020/021 targeted additively | Done |
| T-0070-002 - Prove Application behavior fails without ranked messages | Tester / 2 / Gate 2 | TEST-0070-001/002 RED recorded (missing-symbol compile failure); GREEN 19 unit PASS | Done |
| T-0070-003 - Prove and implement minimal Domain sentinel | Coder / 3 / Application RED | `domain.ErrRankedMessageNotFound` demanded by Application RED compile; domain suite PASS | Done |
| T-0070-004 - Complete Application query and finalizer recap wiring | Coder / 4 / Domain gate | TEST-0070-001/002 GREEN/BLUE with hand-written port doubles | Done |
| T-0070-005 - Prove Infrastructure staging/commit/read on DynamoDB Local | Tester / 5 / Application gate | TEST-0070-003: 8 untagged dynamodb integration tests PASS on local endpoint | Done |
| T-0070-006 - Wire additive routes and adapters | Coder / 6 / Boundary RED | `ranked_messages.go` HTTP, `server.go`, `template.yaml`; TEST-0070-004: 6 http unit PASS | Done |
| T-0070-007 - Verify critical journey and quality | Tester / 7 / GREEN | TEST-0070-005/006: 3 composition journey tests PASS; mandated focused + regression commands PASS; `git diff --check` clean; vet/gofmt clean | Awaiting human review |
| T-0070-008 - Consolidated approved owner | Lead / 8 / final review | REQ-SCC-004/020/021 merged, index updated, dossier archived after explicit owner approval | Done |

TEST-0070-001/002 Application RED is recorded below; remaining tests
are planned until executed. Each RED must fail for absent behavior,
not an environment or fixture error. Standalone tests own their
resources; no test may delete persistent preview tables.
