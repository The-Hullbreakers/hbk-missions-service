---
change_id: CHG-0067
artifact: tasks
status: archived
updated: 2026-11-28
---

# Tasks — Preview calendar CI regression

- [x] Gate 1 — complete plan approved by user (`si`, 2026-11-28): real CI
      regression with real seeder + isolated local DB; retrospective domain
      verification with honest historical Gate 3-DOMAIN record.
- [x] Active artifacts written (change/delta/design/tasks), L2,
      `canonical_action: not_affected`.
- [x] RED — `bash tools/test-workflow-contract.sh` exit 1:
      "integration-tests does not run the seeded mid-season calendar regression".
- [x] Gate 3-BOUNDARY — PASS: CI/tooling boundary only; intended failure
      confirmed before any workflow/runner edits.
- [x] GREEN — workflow step + `tools/test-mid-season-preview.sh`;
      `bash tools/test-workflow-contract.sh` → "Workflow contract OK".
- [x] Retrospective — `TestSeason_PreviewEndDoesNotTriggerRecurringLifecycle`
      appended (file 144 lines); BUG-0066 tasks.md retrospective note added.
- [x] Final verification — `bash -n` ok; non-loopback rejected exit 2 with no
      writes; real run on owned ephemeral container (hbk-bug0067-dynamo,
      127.0.0.1:60948): seeder applied 135 rows + calendar, named test
      `--- PASS: TestMidSeasonPreviewCalendar` with all 7 subtests; container
      stopped/removed; domain focused run 4/4 PASS; `git diff --check` clean;
      catalog validator `--risk L2 --files <9 paths>` PASS.
- [x] Follow-up review corrections (2026-11-29):
      workflow-contract now rejects `if:`/`uses:` inside the named step
      (RED proven: injected `if: ${{ false }}` → CONTRACT FAIL; restored step →
      "Workflow contract OK"); credentials unified to the fixed local `test`/`test`
      pair across seeder, runner, Go client and compose env, removing the hidden
      `-sharedDb` requirement. Verified end-to-end on owned ephemeral containers:
      file-backed without `-sharedDb` (127.0.0.1:50863) PASS, sharedDb in-memory
      PASS; 42/42 python seed unit tests PASS; containers removed.
- [x] Final gate / archival — user approved 2026-11-29; CI green on head
      7e15ec1 (run 46223380133); independent review and security review: no
      blockers; follow-up corrections verified in both DynamoDB modes.

## Post-archive review corrections (2026-11-29)

- specs/index.md: restored the Seasonal Category Competition capability row
  (BUG-0066 remains the last consolidated change; CHG-0067 is `not_affected`)
  and moved the CHG-0067 entry into the Archived Changes table. Cause of the
  defect: the insertion matched the BUG-0066 link inside the capabilities row.
- tools/test-workflow-contract.sh: step capture now ends at the next `      - `
  step opening (awk), not the next `- name:` line, so a following step written
  id/if-first no longer leaks its `if:` into the preview block. Evidence:
  baseline OK; injected `if: ${{ false }}` in the preview step -> CONTRACT FAIL;
  id-first cleanup step -> still OK; injected `uses:` -> CONTRACT FAIL; final OK.
