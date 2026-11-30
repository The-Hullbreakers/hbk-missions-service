# CHG-0069 delta — remote endpoint guard

Canonical action: `not_affected` (nearest capability `mission-board`; tooling
hardening only, no durable product behavior). These requirements describe the
operator tooling itself.

## ADDED

- REQ-0069-001: When `--apply` targets a remote destination — no
  `--endpoint-url` (ambient AWS endpoint) or an endpoint whose hostname is not
  loopback — the CLI MUST reject the invocation with a non-zero exit and an
  error naming `--confirm-remote`, before any AWS call.
- REQ-0069-002: When `--apply` targets a loopback endpoint (`localhost`,
  `127.0.0.1`, `::1`), the CLI MUST proceed without requiring confirmation.
- REQ-0069-003: `--confirm-remote` MUST explicitly authorize a remote `--apply`;
  it has no effect on `--render` or `--dry-run`, which remain unguarded.
- REQ-0069-004: An unparseable or unusual endpoint URL MUST be treated as
  remote (fail-safe).

## Acceptance scenarios (BDD)

### Scenario: operator applies without endpoint or confirmation

Given the ambient environment has AWS credentials,
When the operator runs `seed_missions.py --environment staging --table X --apply`
without `--endpoint-url` and without `--confirm-remote`,
Then the command exits non-zero, prints an error that names `--confirm-remote`,
and performs no AWS call.

### Scenario: operator applies to a non-loopback endpoint without confirmation

When the operator runs `--apply --endpoint-url https://dynamodb.us-east-2.amazonaws.com`
without `--confirm-remote`,
Then the command exits non-zero before any AWS call.

### Scenario: local seeding keeps working unchanged

When the operator runs `--apply --endpoint-url http://localhost:8000`,
Then the guard does not reject the invocation.

### Scenario: deploy pipeline applies intentionally

Given the CI deploy job passes `--confirm-remote`,
When the synchronization step runs against the real environment table,
Then the guard does not reject the invocation.

### Scenario: validation-only modes are unaffected

When the operator runs `--render` or `--dry-run` without `--confirm-remote`,
Then no guard error occurs.
