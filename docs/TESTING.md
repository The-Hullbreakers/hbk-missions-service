# Testing Strategy

## Business-Critical Properties

1. Active limit includes individual contracts and team memberships.
2. Two concurrent acceptances do not exceed the active-mission limit.
3. Two offers from the same template produce a maximum of one active contract per player, including parallel accepts of different versions.
4. The board hides an active template and the command rejects bypass by ID.
5. A terminal state releases the template subject to cooldown/repeatability.
6. Reducing the limit does not cancel existing work.
7. A published version does not change accepted contracts.
8. A single target credits once.
9. Replay of confirmation, credit or placement award is idempotent.
10. Merits never cross season, category or track.
11. Team points are not duplicated in members.
12. Ledger and standings always reconcile.
13. Freeze stops rotations/credits and waits for eligible decisions.
14. A new season starts from scratch and preserves history.
15. Failure of Achievements does not reverse standings.
16. A member who left a contract sees its template again and may retake it; members still active on the contract cannot.
17. The last member's leave also releases that member's reservation and active slot in the same write, so a solo leaver can retake under a fresh slot.
18. A contract write computed on a snapshot taken before a departure can never restore the departed member — ordinary saves, approvals, and stale departures conflict atomically.
19. Submit frees active-limit capacity immediately without freeing the same-definition reservation.
20. Competing approve/reject verdicts commit at most one outcome and never leave a disqualified contract with awarded credits.
21. Review-queue storage reads every result page before filtering pending contracts.
22. A duplicate dispute create can never reopen or overwrite a resolved dispute, and stale dispute writes cannot overwrite verdicts or unrelated dispute entries, and stale aggregate writes cannot erase committed dispute truth.

## Unit Scope

Domain tests limits, statuses, roster, objectives, credits, adjustments, tiebreakers and closure. Application tests orchestration with manual doubles for outgoing ports.

## Integration Scope

- `integration/http`: real boundary for pool, acceptance, contracts and standings.
- `integration/infrastructure`: real local persistence, concurrency, ledger and projection.
- Message boundary: reliable confirmations and idempotent placement awards.

Each scope runs from a clean state and independently. The canonical integration suite is `go test -tags=integration -p=1 ./tests/integration/...`; omitting the tag is only a partial suite. CI and `tools/validate-sdd-change.sh` run the tagged suite, including race validation, and the validator fails when project-wide production coverage is below 90%.

The module pins Go 1.27.4 in `go.mod`; CI reads that version through `go-version-file`. Go 1.27.0 and 1.27.1 must not be used for coverage evidence because their coverage instrumentation can duplicate statement counts and inflate the result. If the local `go` command is older, Go toolchain resolution uses the pinned module version automatically when commands run inside this module.

## Critical E2E

Minimum journey:

1. Set limit two.
2. Publish Bounty PvP and season.
3. Accept two contracts and reject the third.
4. Confirm objectives, including a replay.
5. Verify merits and leaderboard.
6. End one to free a slot in the active-mission limit.
7. Accept another contract.
8. Freeze/end season.
9. Retry placement award without duplicating achievement.
10. Start next season at zero preserving the previous one.

## L3 Gates

Production coverage and critical scope ≥90%, mutation testing, security, concurrency, E2E, rollback and independent Reviewer are mandatory before consolidating.
