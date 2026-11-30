# CHG-0069 tasks

Traceability: requirement -> task -> test path/command -> production files.

## T1 — RED: guard classification and CLI rejection tests

- Requirements: REQ-0069-001, REQ-0069-002, REQ-0069-003, REQ-0069-004.
- Test: `tests/seeds/test_seed_endpoint_guard.py`
  - TEST-SEED-GUARD-001 unit: loopback/remote/unparseable classification cases.
  - TEST-SEED-GUARD-002 CLI subprocess: `--apply` without endpoint and without
    flag exits non-zero, stderr names `--confirm-remote`, no AWS call.
  - TEST-SEED-GUARD-003 CLI subprocess: non-loopback endpoint without flag
    exits non-zero.
  - TEST-SEED-GUARD-005 CLI subprocess: loopback rejection-absence — guard does
    not fire for `http://localhost:8000` (fails later for unrelated reasons in
    the test environment, never with the guard message).
  - TEST-SEED-GUARD-006 unit: `--confirm-remote` authorizes remote targets.
- Command: `python3 -m unittest tests.seeds.test_seed_endpoint_guard -v`
  (also covered by `python3 -m unittest discover -s tests/seeds -v`).
- Expected RED: module exposes no guard classification attribute; CLI exits
  without the guard error.
- TEST-SEED-GUARD-004 contract: `bash tools/test-workflow-contract.sh` expects
  `--confirm-remote` in both deploy invocations — RED because the workflow does
  not carry it yet. NOTE: contract expectation is added together with the
  workflow change in T3; the RED state is evidenced before that edit.
- Gate 3-BOUNDARY: scoped technical review after RED, before production edits.

## T2 — GREEN: guard in `scripts/seed_missions.py`

- Production files: `scripts/seed_missions.py` only.
- Minimum implementation: loopback classification, `--confirm-remote` flag,
  `parser.error` rejection before any AWS call.
- Verify: `python3 -m unittest tests.seeds.test_seed_endpoint_guard -v` green;
  `python3 -m unittest discover -s tests/seeds -v` and
  `python3 -m unittest discover -s tests/unit/seeds -v` green.

## T3 — GREEN: CI workflow and contract expectation

- Production files: `.github/workflows/ci-cd.yml` (two added flag arguments),
  `tools/test-workflow-contract.sh` (one expectation).
- Verify: `bash tools/test-workflow-contract.sh` green; `git diff --check`.

## T4 — Documentation gate

- `seeds/README.md`: destination selection (`--table`, `--region`,
  `--endpoint-url`, `--confirm-remote`) documented separately from the content
  selector (`--environment`); remote `--apply` examples carry the flag.
- README.md checked for seed usage references; update or record no-change reason.

## T5 — BLUE and gates

- BLUE refactor review of the touched Python scope (<150 physical-line
  inventory per module already holds; confirm no regression).
- Security scope review + independent portfolio-security review.
- Coverage gate: not_applicable — no Go production code; recorded per plan.
- Mutation gate: not_applicable — trivial boolean classification.
- Final verify-spec evidence and human review before consolidation.
