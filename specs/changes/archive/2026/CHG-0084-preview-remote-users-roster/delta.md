# CHG-0084 delta — remote users-table source and HandlerName rosters

Canonical action: `not_affected` (nearest capability
`seasonal-category-competition`; operator tooling only, no durable product
behavior). These requirements describe the loader itself.

## ADDED

- REQ-0084-001: `--users-remote` reads `--users-table` through ambient AWS
  credentials and the AWS default endpoint chain instead of the destination
  `--endpoint-url`; without it the users table is read through the same
  endpoint as the destination, exactly as before.
- REQ-0084-002: `--users-region` selects the region for the users-table read
  and defaults to `--region`.
- REQ-0084-003: When `--users-remote` is set, the ambient credential
environment is captured before loopback dummy credentials are installed, so
the remote users read uses the operator's real AWS identity while the local
destination still uses the `test`/`test` pair.
- REQ-0084-004: `active_users` returns the `HandlerName` of each active
  member of the users table; members without a non-empty `HandlerName` are
  excluded, and internal user-profile ids are never used as roster identities.
- REQ-0084-005: `--users` continues to accept explicit roster entries, now
  matched against `HandlerName` usernames; unknown or inactive usernames are
  rejected before any write.
- REQ-0084-006: `--users-table` MUST name an `hbk-users*` table
  (`hbk-users` or `hbk-users-<suffix>`); any other name is rejected before
  any AWS call.
- REQ-0084-007: When the users table is read through ambient AWS, the
  captured environment MUST NOT forward `AWS_ENDPOINT_URL` or
  `AWS_ENDPOINT_URL_DYNAMODB`, so the remote read cannot be silently
  redirected to a non-AWS endpoint.

## Acceptance scenarios (BDD)

### Scenario: local preview with a remote staging roster

Given a local DynamoDB endpoint and `hbk-users-staging` reachable through
ambient AWS credentials,
When the operator runs `--scenario mid-season --endpoint-url
http://localhost:8000 --table hbk-missions-local --users-table
hbk-users-staging --users-remote --users-region us-east-2` (dry run),
Then the roster is read from the staging users table with ambient
credentials while all destination calls still target loopback with dummy
credentials.

### Scenario: roster carries real usernames

Given a users table whose active members have internal ids and distinct
`HandlerName` values,
When `active_users` scans the table,
Then it returns the sorted `HandlerName` values and never the internal ids.

### Scenario: users table without HandlerName contributes no member

Given an active user row lacking `HandlerName` or with a blank one,
When `active_users` scans the table,
Then that member is excluded from the roster.

### Scenario: users table outside the users family is rejected

When the operator passes `--users-table hbk-missions-stg` or any name not
matching `hbk-users*`,
Then the command exits non-zero before any AWS call.

### Scenario: ambient endpoint overrides cannot redirect the remote users read

Given `AWS_ENDPOINT_URL_DYNAMODB` is set in the ambient environment and
`--users-remote` is used with a loopback destination,
When the loader captures the users-read environment,
Then `AWS_ENDPOINT_URL`/`AWS_ENDPOINT_URL_DYNAMODB` are absent from it.

### Scenario: remote users read keeps ambient credentials under loopback destination

Given `--users-remote` with a loopback `--endpoint-url` destination,
When the loader invokes the AWS CLI for the users table,
Then the subprocess environment contains the ambient credentials captured at
startup, not the `test`/`test` dummy pair.
