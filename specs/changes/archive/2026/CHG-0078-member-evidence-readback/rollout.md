---
change_id: CHG-0078
artifact: rollout
status: pending
updated: 2026-12-05
---

# CHG-0078 — Rollout and rollback

1. Deploy is a plain Lambda code update: no new routes, no schema
   migration, no IAM/bucket/CORS/template changes. `media_uri` already
   persists on staged `MeritCredit` items, so members immediately see their
   own references on contracts with staged media — no backfill needed.
2. Existing member contracts gain readback the moment the code lands; the
   member detail projection only ever surfaces URIs the new grant can
   redeem, and vice versa (same `RecipientID == playerID` rule).
3. Rollback is code-only: restoring the member-projection strip and the
   reviewer-only grant check reverts behavior; staged credits and stored
   objects are untouched and need no data action.
4. Verify on staging: member detail shows own `media_uri`; `media-url`
   returns 200 for own staged media and downloads bytes; team-contract and
   foreign-recipient requests return 403; foreign/unknown URIs return 422.
5. Consumer wave (web app) ships separately in its own repository per the
   portfolio plan; this producer wave is independently safe — members
   simply gain a previously impossible readback.
