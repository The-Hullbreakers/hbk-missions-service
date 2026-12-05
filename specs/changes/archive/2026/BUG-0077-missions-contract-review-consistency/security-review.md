---
change_id: BUG-0077
artifact: security-review
status: implemented
security_role: resource-server
updated: 2026-12-05
---

# Security Review — BUG-0077

## Review Scope

The service remains an OIDC-protected resource server. The affected public
operations are already authenticated submit/approve/reject/dispute routes.
No new route, identity input, role, secret, dependency, IAM permission, public
response shape, or event field is planned.

## Trust Boundaries

1. **Authorization:** approve/reject remain `admin`/`moderator`; dispute
   creation remains limited to active roster members. The fix tightens dispute
   creation so authors cannot overwrite moderator-controlled resolution.
2. **Write integrity:** verdict writes must be atomic and exclusive; a stale
   verdict cannot create contradictory contract/ledger state.
3. **Data exposure:** the dispute guard contains internal identifiers only and
   is never projected to a public response.
4. **Error disclosure:** `DISPUTE_ALREADY_EXISTS` reveals only information the
   authorized roster member already knows: their own prior dispute exists.

## Preliminary Findings

| Severity | Finding | Status |
| --- | --- | --- |
| Critical | SEC-0077-01 — dispute authors can erase moderator resolutions by re-creating the deterministic dispute key. | mitigated and independently verified — deterministic guard, append-only creation, and aggregate-write revision fencing |
| High | SEC-0077-02 — racing verdicts can leave a disqualified contract with awarded ledger credits. | mitigated and independently verified — verdict writes fenced on stored pending state |

Final independent `portfolio-security` verification is recorded below.


## Implementation Hardening Notes

Dispute creation now uses a conditional `list_append` of only the new entry in the same DynamoDB transaction as its uniqueness tombstone. Dispute resolution uses a focused conditional update of only the target entry after a consistent read of its stable append index. Neither operation rewrites the contract state, roster data, credit fields, or unrelated dispute entries. This mitigation is local analysis, not independent approval.


## Independent-review Follow-up Scope

The first independent reviews correctly identified the inverse lost-update direction: whole-aggregate writes could erase committed disputes. RED evidence now exists in `evidence/t8-aggregate-write-dispute-red.txt`; the implementation fences those writes by requiring the stored dispute set to match the candidate snapshot on every whole-aggregate put. They also identified stale pre-submit regression of `PENDING_VALIDATION`; RED evidence is `evidence/t6-stale-state-red.txt` and the non-terminal write now rejects that regression.

Remaining non-blocking hardening candidates for explicit human disposition before consolidation: dispute lifecycle preconditions, bounded dispute reason length, and more precise conflict/error mapping for rare departed-set or legacy-data conditional failures. They are not silently approved here.

## Final Independent Verification Snapshot

Independent security verification confirms the original HIGH aggregate-write dispute erasure is fixed by exact dispute-set fencing, and the stale pre-submit pending-review regression is fixed. The terminal-state regression was subsequently closed with lifecycle-state fences. Remaining low items for explicit human disposition: some conditional write conflicts remain opaque generic errors.

## Independent Verification — Terminal Regression Closure

Final independent security verification confirms the terminal-state regression fix: generic non-terminal writes are limited to new rows or stored `ACCEPTED`/`IN_PROGRESS`, generic terminal writes are limited to new rows or stored non-terminal states, and exact dispute-set fencing remains intact across all whole-aggregate write paths, including rows written before focused dispute writes existed. No new blocking or high-severity correctness/security issue was identified.

Residual non-blocking observations: dispute lifecycle state preconditions and reason-length bounds remain hardening candidates; some rare generic-write conflicts still surface as wrapped infrastructure errors rather than precise domain conflict codes.

## Final Independent PR Review Cross-check

Final independent PR review found no blocking or high-severity findings. It confirmed the dispute-erasure and stale-state fixes and identified only non-blocking residual items: intra-stage aggregate lost updates outside this change's targeted versioning scope, opaque conflict errors, and rare unordered-list retry noise.

## Supplementary Coverage/CI Security Review

Independent security review of the coverage-restoration delta found no blocking, high, or medium issue. It verified that preview seeding validates loopback HTTP endpoints before writes, invokes the seed script without shell interpolation, strips the main ambient AWS profile/session variables, forces test credentials, disables EC2 metadata use, and benefits from a second loopback/table validation layer in the seed scripts. It also verified that the coverage gate cannot pass vacuously on an empty profile.

Follow-up fixes applied after this review: the seed subprocess now uses an environment allowlist, the calendar test shares loopback endpoint validation, verdict fence conflicts map pending-state fence movement to `CONTRACT_STATE_INVALID`, dispute projection is deterministic with one bounded resolution retry, compose container names are project-scoped, and the SDD policy timeout is 30 minutes. Residual non-blocking items for explicit human disposition remain the previously recorded intra-stage aggregate versioning, opaque-error, and dispute-hardening limitations.

## Post-archive CI/toolchain correction review (2026-12-05)

Scoped review of the coverage remediation diff: `go.mod` moves the build/test
toolchain pin to Go 1.27.4, `tools/test-workflow-contract.sh` enforces that
pin, documentation records the coverage-toolchain requirement, and the added
tests exercise existing public-boundary error behavior with in-memory doubles.
No production service code, IAM, deployment permission, secret, credential,
network egress, dependency, public contract, authentication, authorization, or
data-exposure behavior changed. CI remains read-only for pull requests
(`contents: read`, `persist-credentials: false`). Security role: `none`;
no new findings.

Independent portfolio-security review of the final remediation diff returned no blocking, high, or medium findings. It confirmed no production, workflow, IAM, dependency, credential, or trust-boundary regression; additive tests remain fail-closed for missing identity and reviewer authorization. Informational coupling between the exact Go pin and the workflow contract is intentional drift protection. Evidence: `evidence/ci-coverage-remediation/independent-reviews.txt`.
