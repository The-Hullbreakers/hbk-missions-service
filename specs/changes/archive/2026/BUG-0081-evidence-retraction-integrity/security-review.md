---
change_id: BUG-0081
artifact: security-review
status: active
updated: 2026-12-06
---

# Security Review — BUG-0081

Independent `portfolio-security` review is required before final approval
(L3; CWE-863 access control, tenant-scoped evidence, new public route,
persistence fencing). Findings and disposition are recorded here.

## Result — 2026-12-06 — PASS (no Critical/High)

Independent `portfolio-security` review of the working diff:

- Authorization re-verified on the replace route (`auth.Authenticate` +
  `canAdjudicate` on initial attempt and conflict retry) and on removal
  reload paths.
- Tenant isolation holds: `NewMediaURI` enforces the contract-owned
  `evidence/{contract_id}/` prefix; tombstone keys and deletes are
  contract-scoped.
- Tombstone/revision fences verified atomic inside
  `TransactWriteItems`; no expression injection (fixed condition strings,
  values via AttributeValue maps); no new IAM/secret/CI exposure.
- `ErrContractWriteConflict` maps to a generic public code — no internal
  detail leaks.

### Findings and disposition

- MEDIUM — failed `WithdrawRetracted` could leave a permanent tombstone
  blocking later credit-bearing writes: **fixed** — the withdraw error now
  propagates so the caller retries (`remove_evidence.go`), covered by
  `TestRemoveEvidenceHandler_UnstagedWithdrawFailurePropagates`.
- LOW — legacy rows without `Revision` tolerate the first post-deploy
  write: accepted residual, documented in `rollout.md`.
- LOW — tombstones have no TTL: documented as follow-up candidate in
  `rollout.md`.
- LOW — nil marker port conflated with media-invalid: wiring always
  provides the store; noted, no change.
