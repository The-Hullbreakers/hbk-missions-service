---
change_id: BUG-0079
artifact: canonical-delta
status: drafted
updated: 2026-12-05
---

# Canonical Delta — mission-contract-fulfillment

## ADDED

### REQ-MCF-028 — Presigned media grants honor a configurable public endpoint

Evidence media grants (`upload_url`, `download_url`) are presigned against
the deployment's S3 endpoint by default. When the deployment configures a
distinct public endpoint for browser-reachable object storage — for example
a TLS-terminating gateway in front of a plain-HTTP local S3 emulator — the
service presigns grants against that endpoint instead. Server-side object
checks are unaffected and always use the internal S3 endpoint. With no
public endpoint configured, grant URLs are identical to the S3 endpoint.

#### SCN-MCF-PRESIGN-PUBLIC-ENDPOINT — Grant URLs use the configured public endpoint

Given a deployment with a configured public media endpoint, when a roster
member requests an evidence upload grant or a media read grant, then the
returned `upload_url`/`download_url` is presigned against the public
endpoint while the stored `media_uri` and all authorization checks are
unchanged.

#### SCN-MCF-PRESIGN-DEFAULT-ENDPOINT — Grants default to the S3 endpoint

Given a deployment without a configured public media endpoint, when a grant
is requested, then the returned URL is presigned against the same endpoint
the service uses for server-side S3 operations, exactly as before.

## MODIFIED

### REQ-MCF-014 — Request an evidence media upload grant

The returned `upload_url` is a presigned PUT against the configured media
grant endpoint (see `REQ-MCF-028`); all other grant properties — server-side
key, content-type binding, ~5-minute expiry, and size bound — are unchanged.

### REQ-MCF-016 — Read grant for stored evidence media

The returned `download_url` is a presigned GET against the configured media
grant endpoint (see `REQ-MCF-028`); all other grant properties — ~15-minute
expiry and authorization rules — are unchanged.

## REMOVED

None.
