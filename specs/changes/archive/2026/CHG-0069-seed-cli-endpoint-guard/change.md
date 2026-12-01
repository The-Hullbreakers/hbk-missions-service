---
change_id: CHG-0069
title: Require explicit confirmation for remote seed applies
status: archived
risk: L2
canonical_action: not_affected
canonical_paths:
  - specs/capabilities/mission-board/spec.md
execution_mode: sequential
primary_workflow: WORKFLOW-COMMON_SDD_IMPLEMENT_CHANGE_WORKFLOW
supporting_workflows:
  - WORKFLOW-COMMON_SDD_SECURITY_GATE_WORKFLOW
base_commit: d699532f8bd4290b15eb4066bb3d87dc8eaf835b
archive_path: specs/changes/archive/2026/CHG-0069-seed-cli-endpoint-guard/
verified_at: 2026-11-30
context_scope: none
---

# CHG-0069 — Remote endpoint guard for the mission seed CLI

## User story

US-0069-001: As a maintainer, I want `seed_missions.py --apply` to refuse writes
to non-loopback destinations unless I pass an explicit `--confirm-remote` flag,
so an operator mistake cannot write seed catalogs into real staging or
production tables.

Origin: issue #7, raised by Devin Review on PR #2. `--environment` selects
seed *content*, not the DynamoDB destination; a manual `--apply` without
`--endpoint-url http://localhost:8000` writes to the ambient AWS endpoint with
ambient credentials.

## Origin and approval

Gate 1: the complete plan — remote classification guard, `--confirm-remote`
flag, CI deploy workflow update, workflow-contract expectation, README
destination documentation, tests and gates recorded in `tasks.md` — was
explicitly approved by the requester on 2026-11-30 before any spec writes or
RED.

## Scope

- `scripts/seed_missions.py`: destination classification plus `--confirm-remote`
  guard evaluated before any AWS call.
- `.github/workflows/ci-cd.yml`: both deploy seed invocations pass
  `--confirm-remote` explicitly.
- `tools/test-workflow-contract.sh`: contract expectation for the hardened
  invocations.
- `seeds/README.md`: destination selection documented separately from the
  content selector; remote `--apply` examples updated.
- `tests/seeds/test_seed_endpoint_guard.py`: new unit/CLI test module.
- No Lambda production code, domain, application, IAM, permission, secret,
  dependency, catalog content, or deploy-behavior changes beyond the added flag.

## Non-goals

- No interactive prompt: the flag is the non-interactive confirmation, safe for CI.
- `--dry-run` and `--render` behavior unchanged (read-only / offline).
- `seed_local_missions.py` and `seed_season_scenarios.py` already restrict
  themselves to loopback; they are not modified.

## Risk, gates, and rollback

L2: operator tooling plus CI deploy workflow, following the CHG-0068 precedent;
no auth, tenant, secret, or public-boundary change. Security role: scoped
review of endpoint/credential targeting and the CI workflow edit; independent
portfolio-security review requested per repository routing.

Coverage gate: no Go production code is touched; the Go coverage profile is
unaffected. The Python seed tooling keeps its unittest suite as executable
evidence. Mutation gate: `not_applicable` — the guard is a trivial boolean
classification, not non-trivial business logic. Critical E2E: `not_applicable`
for L2.

Rollback = remove the guard, the flag, the CI argument, and the contract
expectation; no catalog or deployed state is affected.

## Verification evidence

- RED (before production edits): `python3 -m unittest tests.seeds.test_seed_endpoint_guard -v`
  failed with 14 errors + 3 failures — `is_remote_target`/`remote_guard_error`
  absent, `--confirm-remote` unrecognized, and TEST-SEED-GUARD-002 demonstrated
  the original exposure: the unguarded `--apply` reached real AWS and only
  failed on invalid dummy credentials (`UnrecognizedClientException`).
  `bash tools/test-workflow-contract.sh` failed with
  `missing: table hbk-missions-stg --region us-east-2 --apply --confirm-remote`.
- Gate 3-BOUNDARY: passed — every RED fails for the missing feature, not for
  test defects; positive paths (loopback, confirmed remote) are pinned; dummy
  invalid credentials make real writes impossible during RED.
- GREEN: 12/12 guard tests pass; `python3 -m unittest discover -s tests/seeds`
  21 OK (1 pre-existing skip); `python3 -m unittest discover -s tests/unit/seeds`
  48 OK; `bash tools/test-workflow-contract.sh` OK; `python3 -m py_compile` OK;
  `git diff --check` OK.
- BLUE: no refactor needed — minimum implementation, `seed_missions.py` at 84
  physical lines (<150), consistent with sibling-script style.
- Documentation gate: `seeds/README.md` documents destination selection
  separately from the content selector and updates the remote `--apply`
  example; root `README.md` and `docs/` carry no seed-CLI usage — no-change reason.
- Coverage gate: `not_applicable` — no Go production code touched; Python
  tooling evidence is its unittest suite. Mutation gate: `not_applicable` —
  trivial boolean classification. Critical E2E: `not_applicable` for L2.
- Security gate: independent portfolio-security review verdict
  **approve-with-comments**, no high/medium findings. Empirically verified 18
  URL classification edge cases (userinfo tricks, alternate loopback spellings,
  IPv6 forms) — all fail closed; no bypass found. Accepted low/informational
  comments: resolver-tampering is outside the operator-error threat model;
  userinfo-on-loopback cannot redirect traffic off localhost; the
  confirmed-remote CLI test is safe by construction (dummy credentials, env
  scrubbing verified) and intentionally exercises the real code path fast.

## Post-archive review fixes (PR #8)

Independent portfolio-pr-reviewer verdict: approve-with-comments. Actionable
feedback applied before delivery:

- Medium — the new guard tests were invisible to CI because the workflow and
  Makefile discovery pattern was `-p 'test_seed_missions.py'`. Broadened to
  `-p 'test_seed_*.py'` in both (`test_seed_integration.py` self-skips without
  `DYNAMODB_SEED_TEST_ENDPOINT`), plus the workflow-contract expectation.
  Verified locally: the broadened discovery runs 21 tests OK (1 pre-existing
  skip).
- Low — negative-assertion CLI tests could pass on a pre-parse crash; both now
  also assert the `Seed failed:` marker proving the run passed argument parsing.
- Nit — design.md function-name drift corrected.

Re-verified after the fixes: guard tests 12/12 OK, broadened discovery OK,
`bash tools/test-workflow-contract.sh` OK, `git diff --check` OK.

## Devin Review finding (PR #8)

🟡 malformed loopback endpoints (`http://localhost:800O`, out-of-range ports,
scheme-relative `//localhost:8000`) were classified as loopback because the port
was never parsed, violating REQ-0069-004 fail-safe. Fixed through RED/GREEN:
`is_remote_target` now forces port validation inside the `ValueError` handler
and requires an absolute `http`/`https` scheme; malformed loopback spellings
require `--confirm-remote`. New classification tests cover invalid ports,
missing schemes, and well-formed loopback with and without explicit port.
Re-verified: 14/14 guard tests OK, broadened discovery OK, unit seed suite OK.

## Devin Review second round (PR #8)

Three findings applied:

- `design.md` documented a hostname-only exemption; updated to record the
  scheme and port validation the implementation enforces.
- The confirmed-remote CLI test sent a live DynamoDB request dependent on AWS
  connectivity (60s subprocess timeout vs 120s AWS call timeout). It now uses
  `http://example.com:99999` — remote-classified (fail-safe malformed) and
  rejected by the AWS CLI during local validation in ~0.4s, fully hermetic.
  A first iteration with `127.0.0.2` was rejected after local measurement showed
  macOS does not refuse it quickly.
- `make seed-tests` with `DYNAMODB_SEED_TEST_ENDPOINT` exported also ran the
  integration suite, leaving tables behind — a side effect of broadening the
  discovery pattern. The target now empties the variable for the run; verified
  with the variable exported: integration skips (`skipped=1`).

Re-verified: 14/14 guard tests OK, `make seed-tests` OK with and without the
endpoint exported, workflow contract OK, `git diff --check` OK.

## Devin Review third round (PR #8)

The positive CLI tests accepted any `Seed failed:` error after argument
parsing, so an unrelated AWS CLI failure could pass them without proving the
run reached the endpoint transport. Both now assert
`Seed failed: AWS query failed` — the wrapper raised by `seed_aws.py` inside
`AWS.call`, which proves execution passed the guard and reached the DynamoDB
query against the classified destination. Verified against real CLI output for
both endpoints before strengthening.

## Devin Review fourth round (PR #8)

Both positive CLI tests depended on the real `aws` executable and its
version-specific messages: without `aws` on PATH they failed even when the
guard correctly allowed the apply, and any transport-stage failure — not the
malformed endpoint validation — satisfied them. They now prepend a hermetic
stub `aws` executable (fails fast echoing its arguments) to PATH and assert
both the `AWS query failed` transport wrapper and the exact endpoint URL in
the echoed invocation. This proves the run passed the guard and the classified
destination reached the transport, with no AWS CLI installation, network, or
timing dependency. Suite runs in ~0.5s; 14/14 OK, `make seed-tests` OK.

## Devin Review fifth round (PR #8)

The stub echo assertions matched the endpoint URL anywhere in the arguments,
so passing it under the wrong AWS CLI option would still pass. Both positive
tests now assert the adjacent pair `--endpoint-url <url>`, pinning the exact
transport option.

## Final review

Approved — the requester reviewed the complete evidence on 2026-11-30 and
approved consolidation and archive.
