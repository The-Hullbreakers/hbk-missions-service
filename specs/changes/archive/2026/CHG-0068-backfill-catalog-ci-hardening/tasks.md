---
change_id: CHG-0068
artifact: tasks
status: archived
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
- [x] Follow-up Gate 3-BOUNDARY — the new assertion only reads the named
      `unit-tests` step; the workflow command and permissions remain unchanged.
      The contract requires the exact `run:` command and rejects `if:`/`uses:`
      so the step cannot be disabled or redirected.
- [x] Follow-up RED/GREEN — temporarily changed the named step to `run: true`;
      contract failed with `unit-tests does not run the Python seed unit
      suite`. Then injected `if: false`; contract failed with
      `the Python seed unit suite must execute unconditionally`. Restored the
      workflow command; `bash tools/test-workflow-contract.sh` passes.
- [x] Follow-up RED — YAML space-before-colon bypass: injected `if : false`
      (valid YAML, equivalent to `if: false`) into the seed step; the contract
      incorrectly passed (`Workflow contract OK`), proving the reviewer
      finding before any regex change.
- [x] Follow-up GREEN — widened the unconditional-execution regex to
      `^        (if|uses)[[:space:]]*:` in both the seed-suite and the
      mid-season regression checks (same defect class in the same file); with
      `if : false` injected the seed check fails with
      `the Python seed unit suite must execute unconditionally` and the
      mid-season mutation fails with
      `the mid-season calendar regression step must execute unconditionally`.
      Restored the workflow; `bash tools/test-workflow-contract.sh` passes and
      `bash -n` is clean. Probed forms: `if: false`, `if : false`,
      `uses: x/y`, `uses : x/y` — all matched.
- [x] LAYER-GATE-APPLICATION — not applicable: application is not_affected;
      recorded here for outer-layer routing completeness.
- [x] RED — development_layer: infrastructure —
      `go test ./tests/unit/missions/infrastructure/dynamodb -run TestLocalBackfillManifestsRejectNonRegularAllowlistedFile -count=1`
      failed: the loader blocked on the named pipe (300 ms bound), proving the
      blocking defect before the fix.
- [x] Original GREEN — development_layer: infrastructure — the loader was
      changed to `Lstat` every allowlisted path and reject non-regular files
      before opening; focused tests passed. Gate 3 was not recorded before
      this original GREEN. This history is preserved; the follow-up Gate 3
      assessment and revalidation below do not claim otherwise.
- [x] Follow-up Gate 3-INFRASTRUCTURE (2026-11-29, before revalidation):
      reviewed `LoadLocalBackfillTranslationManifests`, the fixed nine-name
      allowlist, `readReviewedManifest`, and the named-pipe unit test. The
      loader is local-only and its caller enforces a plain HTTP loopback
      endpoint; it reads local reviewed files and does not create a cloud
      client in this loader. `Lstat` rejects a pre-existing FIFO before
      `os.Open`, and the isolated temp-dir test bounds the observation. The
      scoped check passes for the reported static non-regular-file failure.
      Residual: a concurrent same-user filesystem replacement between `Lstat`
      and `Open` is outside this local-tool threat model. This is a
      follow-up assessment, not a retroactive claim about the original
      sequence.
- [x] Revalidation RED — after the scoped Gate 3 assessment, temporarily
      removed the regular-file check and ran
      `go test ./tests/unit/missions/infrastructure/dynamodb -run TestLocalBackfillManifestsRejectNonRegularAllowlistedFile -count=1`.
      The test failed at its 300 ms bound because the loader blocked on the
      named pipe.
- [x] Revalidation GREEN — restored the `Lstat` guard and reran the same
      focused command; the named-pipe test passed immediately with the
      validation error. No workflow or manifest contents were changed by this
      revalidation.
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
- [x] Independent portfolio-security review — requested per repository
      routing, but the reviewer subagent could not start because its model hit
      the rate limit. Manual diff review found no new CI permissions, secrets,
      deployment credentials, or network access; the new step inherits
      `contents: read` and `persist-credentials: false`. The `Lstat` check
      prevents a pre-existing FIFO from blocking; a same-user concurrent
      filesystem replacement remains outside the local-tool threat model.
      Recorded as unavailable, not approved; the requester merged PR #5 with
      this item pending, accepting that residual.
- [x] Final gate / consolidation — the requester merged PR #5 on 2026-11-30
      (head 5b21aec, merge commit 59eb399), which is the final human review.
      coverage/mutation/E2E gates: not required for this localized L2
      tooling/CI scope; security role none with the scoped review above.
      Consolidated: archived to `specs/changes/archive/2026/CHG-0068-backfill-catalog-ci-hardening/`,
      index updated, no active copy remains.
