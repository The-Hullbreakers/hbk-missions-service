---
change_id: CHG-0085
artifact: tasks
status: archived
updated: 2026-12-07
---

# Tasks — Issue evidence thumbnail upload and read grants

- [x] Gate 1 — portfolio plan + tests approved by user in main Devin
      session 2026-12-07 (producer wave 2; approval reused, recorded in
      change.md).
- [x] Gate 2 — active delta artifacts (change.md, delta.md, design.md,
      tasks.md); registry session `devin-chg-0085-thumbnails` active;
      test infra reserved (chg-0085 compose project, 18085/14585).
- [x] T-085-01 — Application RED: `tests/unit/missions/application/
      evidence_thumbnail_test.go`, `evidence_read_variant_test.go`,
      `evidence_read_variant_edges_test.go`,
      `evidence_remove_thumbnail_test.go` + extended removal-doubles
      expectations. RED output (2026-12-07): build failed —
      `undefined: application.NewRequestEvidenceThumbnailHandler`,
      `handler.HandleWithVariant undefined`,
      `undefined: application.ObjectStat`,
      `undefined: domain.ErrInvalidEvidenceVariant`,
      `uri.Thumbnail undefined`, `undefined: domain.AllowedThumbnailType`.
- [x] T-085-02 — Demanded Domain RED → GREEN/BLUE:
      `tests/unit/missions/domain/media_uri_thumbnail_test.go`;
      production `domain/media_uri.go` (`Thumbnail`, `AllowedThumbnailType`,
      `.thumb` suffix rule) and `domain/errors.go`
      (`ErrInvalidEvidenceVariant`). Domain tests green 2026-12-07.
      LAYER-GATE-DOMAIN: pass.
- [x] T-085-03 — Application GREEN: `request_evidence_thumbnail.go`
      (new), `request_evidence_read.go` (`HandleWithVariant`, gate order
      preserved on parent), `evidence_media_ports.go` (`ObjectStat`,
      `EvidenceObjectStatter`, `ReadGrant.MediaKind`, `EvidenceBlobStore`
      embed), `remove_evidence.go`/`remove_evidence_unstaged.go`
      dual-key delete (thumb-first on the unstaged path).
      `go test ./tests/unit/...` → all ok. LAYER-GATE-APPLICATION: pass.
- [x] T-085-04 — Boundary RED:
      `tests/integration/http/evidence_thumbnail_test.go` +
      `evidence_media_variant_test.go`;
      `tests/integration/infrastructure/s3/evidence_store_thumbnail_test.go`;
      `tests/integration/composition/evidence_thumbnail_e2e_test.go`.
      RED output (2026-12-07): vet failed —
      `store.Stat undefined`, `undefined: missionhttp.RequestEvidenceThumbnailHandler`.
      Gate 3-BOUNDARY: pass.
- [x] T-085-05 — Boundary GREEN: `interface/http/evidence_thumbnail.go`
      (new route, 201 `{upload_url, thumbnail_uri}`), `evidence_read.go`
      (`variant` request, `media_kind` omitempty response,
      `ErrInvalidEvidenceVariant`→400), `errors.go`
      (`BAD_REQUEST` mapping), `s3.EvidenceStore.Stat` (HeadObject),
      composition wiring + route, `template.yaml`
      `MissionsEvidenceThumbnailRoute`. Boundary tests green on dedicated
      containers (18085/14585).
- [x] T-085-06 — BLUE: line inventory — every in-scope maintained file
      < 150 lines (largest: composition/server.go 149,
      s3/evidence_store.go 137, request_evidence_read.go 139);
      `fakeEvidenceStore` split to `evidence_store_double_test.go`;
      Clean Architecture preserved (domain rule in `MediaURI.Thumbnail`,
      focused `EvidenceObjectStatter` port, thin adapters); gofmt/vet
      clean.
- [x] T-085-07 — Verification (2026-12-07, dedicated containers
      `chg-0085-*` on 18085/14585):
      - `go test ./tests/unit/...` → all ok.
      - `go test -p=1 ./tests/integration/...` → all ok.
      - `tools/validate-sdd-change.sh` → `SDD validation passed`
        (gofmt, vet, unit, integration, `-race`, coverage:
        project 90.12%, domain 95.24%, application 92.26%).
      - Affected-scope coverage: `media_uri.go` 100%,
        `request_evidence_thumbnail.go` 100%, `request_evidence_read.go`
        ≥93% per function, `evidence_thumbnail.go` 76.9% (same shape as
        existing upload handler), `s3.Stat` covered by real LocalStack
        round-trip.
      - `sam validate --template-file template.yaml` → valid SAM template.
      - `tools/test-workflow-contract.sh` → `Workflow contract OK`.
      - Security review: new public route behind the same auth middleware
        and `canAdjudicate` + `IN_PROGRESS` guards as `upload-url`;
        image-only, 512 KiB bound; private bucket; no identity/secret/
        permission changes — no Critical/High findings.
      - Documentation gate: `docs/API-CONTRACT.md` and
        `docs/API-GUIDE-FRONTEND.md` document the evidence routes but sit
        outside this session's registered owned scope — recorded for the
        final review / main-session follow-up.
      - Clean-up gate: no routed refactor remains.
- [x] T-085-08 — Security repair (independent review FINDINGS: 1 Medium,
      2 Low; 2026-12-07):
      - RED recorded: domain tests failed to build —
        `thumb.IsThumbnail undefined`; application tests failed to build —
        `too many arguments in call to NewRequestEvidenceThumbnailHandler`.
        Gate 3 (repair scope): pass — tests demand the new domain rule,
        the focused port, and the new gate behavior.
      - M1 GREEN: `RequestEvidenceThumbnailHandler` gained
        `EvidenceObjectExistence`; member manifest gate
        (`CanReadContractEvidence`) before storage probes, reviewer bypass
        mirroring upload-url's `canAdjudicate`, retraction denial for all
        callers, parent `Exists` requirement, write-once `.thumb` check;
        `reloadContract` for manifest freshness; `.thumb` parents rejected.
      - L1 GREEN: `.thumb` suffix reserved — `confirm`/`ReplaceEvidence`
        reject with `ErrEvidenceMediaInvalid`; `attachEvidence`/
        `RestoreEvidenceMedia` skip `.thumb` entries.
      - L2 + Info: residual risks documented in design.md — presigned PUTs
        rely on the declared bound like upload-url; no S3 POST policies.
      - Boundary: `evidence_thumbnail_test.go` (member unattached 403,
        phantom/write-once 422) + e2e journey reordered (attach → grant →
        rejections → variant read → dual delete).
      - Verification: `go test ./tests/unit/...` all ok;
        `go test -p=1 ./tests/integration/...` all ok on chg-0085
        containers (18085/14585); `tools/validate-sdd-change.sh` →
        `SDD validation passed` (gofmt, vet, unit, integration, `-race`,
        coverage: project 90.13%, domain 95.25%, application 92.31%);
        all maintained files <150 lines.
- [x] Final review — approved by the user 2026-12-07; independent
      security review FINDINGS repaired (M1, L1; L2/Info residual);
      delta consolidated into `mission-contract-fulfillment` (REQ-MCF-030
      added; REQ-MCF-015/016/028/029 modified), change archived under
      `specs/changes/archive/2026/`, registry updated, PR opened against
      `staging` (merge left to the reviewer).
