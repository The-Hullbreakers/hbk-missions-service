# CHG-0070 - Security review plan

status: pending
role: authenticated member
trust_boundary: session -> HTTP -> ranked-messages Application ->
DynamoDB recap/receipt read model; finalization -> recap staging ->
guarded commit

Risk: a request must never select another player's placement or
receipt. Identity comes only from `domain.CallerIdentity` extracted
from the authenticated context at the HTTP boundary; no player ID is
accepted from path, query, or body. The recap read path must expose
only the caller's own rank/merits/participant count for the latest
published official recap — never evidence, contract IDs, other
players' rows, or raw storage errors. Acknowledgement writes are
conditional puts bound to player + message ID with no TTL; ineligible
IDs produce no write. The commit extension adds two constant-size
transaction items — verify no per-player fan-out, no new IAM actions,
no SNS coupling, and no scan on player requests. `Cache-Control:
private, no-store` prevents shared caching of per-player data.

Checks pending: caller isolation (unit + composition), correct
401/404 codes, error content safety (no raw errors), query shape
(limit-1 order query + point reads only), receipt idempotence,
finalize regression, and no Critical/High findings.
