---
change_id: BUG-0086
artifact: canonical-delta
status: archived
updated: 2026-12-07
---

# Canonical Delta — mission-contract-fulfillment

## MODIFIED

### REQ-MCF-016 — Read grant for stored evidence media

- A `media_uri` carrying the reserved `.thumb` suffix is never a valid
  reference: it resolves `422` `EVIDENCE_MEDIA_INVALID` for every caller
  after the member manifest gate, so retraction and existence checks can
  never run against a derived key instead of its parent.
- The optional `variant` field defaults to `"original"` only when the
  field is absent; an explicit `null`, empty string, or non-string value
  resolves `400` `BAD_REQUEST` before any contract read.
- For `variant: "thumbnail"`, `media_kind` is populated only when the
  parent metadata lookup succeeds and reports a stored parent; a failed
  parent stat omits the field rather than failing the grant.

#### SCN-MCF-MEDIA-READ-THUMB-KEY — Derived key rejected as media reference

Given a stored `.thumb` object whose parent is retracted, when a reviewer
requests a read grant with the `.thumb` reference as `media_uri`, then the
response is `422` `EVIDENCE_MEDIA_INVALID` and no grant is issued; a
member receives the identical `403` manifest-gate denial as any
unattached reference.

#### SCN-MCF-MEDIA-READ-VARIANT-PRESENCE — Explicit empty variant rejected

Given an authorized caller, when the request carries `variant: null`,
`variant: ""`, or a non-string `variant`, then the response is `400`
`BAD_REQUEST`; an absent `variant` field still resolves the original
media grant.

### REQ-MCF-030 — Issue an evidence thumbnail upload grant

- The issued upload grant is write-once at the store, not only at grant
  issuance: the presigned PUT is signed with `If-None-Match: *`, so the
  client must send that header and S3 rejects the write with `412`
  whenever the `.thumb` key is already stored, even while the grant is
  still valid.
- The service's S3 permissions include `s3:ListBucket` on the evidence
  bucket so object-existence probes resolve `404` for missing keys
  instead of `403`, keeping first thumbnail uploads and missing-thumbnail
  reads functional under the deployed role.

#### SCN-MCF-THUMB-GRANT-WRITE-ONCE — Stored key rejects the signed PUT

Given a valid thumbnail grant whose `.thumb` key is already stored, when
the client PUTs with the signed `If-None-Match: *` header, then S3
rejects the write with `412` — the second write never lands.
