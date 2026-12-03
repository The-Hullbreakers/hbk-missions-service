# CHG-0070 - Rollout and rollback

status: pending

1. Land the additive routes and finalization extension together; the
   recap marker is only written by `CommitWithRecap`, so deploying
   the reader before any finalize simply yields `[]`/intro-only
   responses — a safe partial state.
2. Deploy the two new authenticated routes; existing leaderboard,
   overall standings, statistics, history, freeze, and finalize
   routes are unchanged and must keep working throughout.
3. Older finalized seasons are intentionally not backfilled; only
   seasons finalized after this change publish recaps.
4. If the ranked-messages surface misbehaves, roll back the two
   routes (clients degrade to no messages) — staged recap rows and
   receipts are inert without the routes, and a backend rollback
   commits future finalizations without markers so unfinished
   snapshots are never exposed.
5. No data migration, table change, IAM change, or SNS coupling is
   planned; the existing table and permission scope are reused.
6. Rows staged under an abandoned attempt (force-recovered lock with a
   re-minted cutoff) are keyed by that attempt's cutoff, so they can
   never conflict with or be exposed by the resumed attempt — they are
   inert storage residue only, safe to leave or sweep manually; no
   runbook deletion is required for correctness.
