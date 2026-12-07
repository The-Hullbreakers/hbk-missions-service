---
change_id: BUG-0086
artifact: tasks
status: active
updated: 2026-12-07
---

# Tasks — Harden evidence thumbnail grants against review findings

| ID | Task | work_type | Status | Wave |
| --- | --- | --- | --- | --- |
| T-0086-001 | Write L2 active delta artifacts | sdd-evidence | done | spec |
| T-0086-002 | RED: unit tests for thumb-key rejection, stat-error tolerance, write-once presign; HTTP tests for explicit empty/null variant | unit-test | done | app |
| T-0086-003 | GREEN: `PresignUploadOnce` port + S3 `If-None-Match` signing; `.thumb` media_uri rejection; tolerant `media_kind`; variant presence decoding; `s3:ListBucket` | production | done | app |
| T-0086-004 | Companion client change: thumbnail PUT sends `If-None-Match: *`, maps `412` | production | done | client |
| T-0086-005 | Run unit + integration suites, `sam validate`, doc updates | verification | done | verify |
| T-0086-006 | Run cleanup, security/PR review triggers, and final human review | final-gate | done | final |

## Requirement to Test to Production Map

- `REQ-MCF-030` write-once / `SCN-MCF-THUMB-GRANT-WRITE-ONCE` →
  `TEST-0085-APP-010` (unit, `evidence_thumbnail_test.go`) +
  `TEST-0085-INF-003` (integration, `evidence_store_thumbnail_test.go`:
  `X-Amz-SignedHeaders` contains `if-none-match`) →
  `internal/missions/application/evidence_media_ports.go`,
  `internal/missions/application/request_evidence_thumbnail.go`,
  `internal/missions/infrastructure/s3/evidence_store_presign.go`;
  client side `hbk-web-app` `evidenceMediaThumbnail.ts` +
  `missionsAndSeasonsApi.lifecycle.ts`.
- `SCN-MCF-MEDIA-READ-THUMB-KEY` → `TEST-0085-APP-025/026`
  (`evidence_read_variant_test.go`) →
  `internal/missions/application/request_evidence_read.go`.
- `SCN-MCF-MEDIA-READ-VARIANT-PRESENCE` → `TEST-0085-HTTP-009`
  (`evidence_media_variant_test.go`) →
  `internal/missions/interface/http/evidence_read.go`.
- Stat-error tolerance → `TEST-0085-APP-027` + updated
  `TEST-0085-APP-018` (`evidence_read_variant_edges_test.go`) →
  `internal/missions/application/request_evidence_read.go`.
- `s3:ListBucket` probe fix → `template.yaml` `EvidenceBucketList`
  statement (deployment-verified on AWS; LocalStack does not model the
  403-vs-404 distinction).

## Gates and evidence

- Gate 1 plan approval: approved by the user on 2026-12-07 for all five
  findings plus the `hbk-web-app` companion change.
- Gate 3-APPLICATION: passed 2026-12-07 — classified RED recorded in
  `evidence/test-evidence.txt`; GREEN unit and integration tests pass.
- Independent reviews 2026-12-07: portfolio-security — no Critical/High;
  all five findings confirmed remediated (residual Low/Info items
  dispositioned: declared-size bound remains advisory, `s3:ListBucket`
  kept unconditioned because `HeadObject` does not populate `s3:prefix`,
  AWS-only behaviors flagged for deployed verification).
  portfolio-pr-reviewer — no Critical/High; Medium items repaired in the
  same commit (test files back under 150 lines, `PresignUploadOnce`
  segregated into `EvidenceWriteOncePresigner`, web-app tests added for
  header forwarding and 412 mapping). Rollout note: deploy the web-app
  with/before the service — older clients fail thumbnail PUTs closed.
- Verification 2026-12-07: `go test ./tests/unit/...` all ok;
  `S3_TEST_ENDPOINT=http://localhost:4566 DYNAMODB_TEST_ENDPOINT=http://localhost:8000
  go test -p=1 ./tests/integration/...` all ok; `sam validate` valid
  (pre-existing W1030 lint note on the SNS topic `Ref` unchanged);
  web-app `tsc -b`, eslint on touched files, and vitest services/hooks
  scope green (471 tests).

- [x] Final review — approved by the user 2026-12-07; independent
      portfolio-security review reported no Critical/High and confirmed all
      five findings remediated; delta consolidated into
      `mission-contract-fulfillment` (REQ-MCF-016 and REQ-MCF-030 modified),
      change archived under `specs/changes/archive/2026/`, merged to staging
      via PR #20 (merge commit 0f64c22).
