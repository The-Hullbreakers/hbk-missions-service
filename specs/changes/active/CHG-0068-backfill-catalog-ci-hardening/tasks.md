---
change_id: CHG-0068
artifact: tasks
status: implemented
updated: 2026-11-29
---

# Tasks — Backfill loader hardening and catalog CI coverage

- [x] Gate 1 — complete corrective plan approved by the requester on
      2026-11-29 before spec writes or RED: regular-file validation, CI
      seed-suite discovery plus contract expectation, PR description fix, and
      honest evidence recording. The two fixes are independent scopes; each
      followed its own RED → GREEN, and the tasks are grouped by layer.
- [x] Active artifacts written (change/delta/design/tasks), L2,
      `canonical_action: not_affected`.
- [x] RED — development_layer: boundary — added the
      `discover -s tests/unit/seeds` expectation to
      `tools/test-workflow-contract.sh` first; run failed with
      `CONTRACT FAIL: missing: discover -s tests/unit/seeds` before any
      workflow edit.
- [x] Gate 3-BOUNDARY — PASS: the contract script only reads the workflow
      file; the intended failure was confirmed before editing; the CI step
      added later runs inside the existing `unit-tests` job with
      `permissions: contents: read` and `persist-credentials: false`, no new
      secrets, no deploy credentials, no extra network egress.
- [x] GREEN — development_layer: boundary — one additive step
      `Test Python seed unit suite` in the `unit-tests` job; contract passes;
      exact CI command passes 45/45 tests locally including
      `TeamMissionCatalogTest`.
- [x] LAYER-GATE-APPLICATION — not applicable: application is not_affected;
      recorded here for outer-layer routing completeness.
- [x] RED — development_layer: infrastructure —
      `go test ./tests/unit/missions/infrastructure/dynamodb -run TestLocalBackfillManifestsRejectNonRegularAllowlistedFile -count=1`
      failed: the loader blocked on the named pipe (300 ms bound), proving the
      blocking defect before the fix.
- [x] GREEN — development_layer: infrastructure — the loader now `Lstat`s
      every allowlisted path and rejects non-regular files before opening;
      focused tests pass, full dynamodb unit package passes.
- [x] BLUE — extracted the shared nine-file legacy fixture helper in the
      backfill test (92 lines, behavior-preserving); no production refactor
      needed — the validation mirrors the sibling loader's existing rule.
- [x] Verification — `go test ./tests/unit/...` OK; `go vet ./...` OK;
      `gofmt -l .` clean; `git diff --check` clean;
      `bash tools/test-workflow-contract.sh` → Workflow contract OK;
      `python3 -B -m unittest discover -s tests/unit/seeds -v` → 45 tests OK;
      loopback publication suite 5/5 OK against DynamoDB Local with the TEAM
      sidecar present; structural validator `--risk L2 --files <10 paths>` →
      PASS.
- [ ] Independent portfolio-security review — requested per repository
      routing, but the reviewer subagent could not start because its model hit
      the rate limit. Manual diff review found no new CI permissions, secrets,
      deployment credentials, or network access; the new step inherits
      `contents: read` and `persist-credentials: false`. The `Lstat` check
      prevents a pre-existing FIFO from blocking; a same-user concurrent
      filesystem replacement remains outside the local-tool threat model.
      This manual check is not a substitute for the required independent
      review, so security validation remains pending.
- [ ] Final gate / consolidation — pending final human review; not claimed.
      coverage/mutation/E2E gates: not required for this localized L2
      tooling/CI scope; security role none. Independent CI security review
      remains pending as recorded above.
