"""Run isolated Go overlay mutants without modifying working-tree source."""

import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[5]
CASES = [
    (
        "domain-duplicate-dispute-check",
        "internal/missions/domain/dispute.go",
        "if _, exists := c.disputes[disputeID]; exists {",
        "if _, exists := c.disputes[disputeID]; !exists {",
        ["./tests/unit/missions/domain", "-run", "^TestRaiseDispute_DuplicateResolvedRejected$"],
    ),
    (
        "http-duplicate-dispute-public-code",
        "internal/missions/interface/http/errors.go",
        'return "DISPUTE_ALREADY_EXISTS"',
        'return "INVALID_REQUEST"',
        ["./tests/integration/http", "-run", "^TestDisputeEndpoint_ReraiseResolvedDisputeRejected$"],
    ),
    (
        "approval-prior-state-fence",
        "internal/missions/infrastructure/dynamodb/contract_store_review.go",
        "#state = :pending_validation",
        "#state <> :pending_validation",
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_ApprovalCannotOverwriteCommittedRejection$"],
    ),
    (
        "rejection-prior-state-fence",
        "internal/missions/infrastructure/dynamodb/contract_store_reject.go",
        "#state = :pending_validation",
        "#state <> :pending_validation",
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_RejectionCannotOverwriteCommittedApproval$"],
    ),
    (
        "submit-active-slot-release",
        "internal/missions/infrastructure/dynamodb/contract_store.go",
        "if contract.State == domain.ContractPendingValidation {\n\t\t\titems = append(items, rosterReleaseTx",
        "if contract.State != domain.ContractPendingValidation {\n\t\t\titems = append(items, rosterReleaseTx",
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_SubmitReleasesActiveSlotsAndKeepsDefinitionReservation$"],
    ),
    (
        "review-pagination-loop",
        "internal/missions/infrastructure/dynamodb/contract_store_list.go",
        "for paginator.HasMorePages() {",
        "for false {",
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_ListPendingReviewReadsAllPages$"],
    ),
    (
        "dispute-uniqueness-guard",
        "internal/missions/infrastructure/dynamodb/contract_store_dispute.go",
        'ConditionExpression: aws.String("attribute_not_exists(PK) AND attribute_not_exists(SK)"),',
        "ConditionExpression: nil,",
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_StaleDisputeCreateCannotOverwriteResolution$"],
    ),
    (
        "dispute-conflict-index-classification",
        "internal/missions/infrastructure/dynamodb/contract_store_condition.go",
        'aws.ToString(canceled.CancellationReasons[index].Code) == "ConditionalCheckFailed"',
        'aws.ToString(canceled.CancellationReasons[index].Code) != "ConditionalCheckFailed"',
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_StaleDisputeCreateCannotOverwriteResolution$"],
    ),
    (
        "approval-retry-equivalence",
        "internal/missions/infrastructure/dynamodb/contract_store_review.go",
        "slices.Equal(stored.RejectedUnits(), contract.RejectedUnits())",
        "!slices.Equal(stored.RejectedUnits(), contract.RejectedUnits())",
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_ExactApprovalRetryIsDuplicate$"],
    ),
    (
        "dispute-append-only-create",
        "internal/missions/infrastructure/dynamodb/contract_store_dispute.go",
        "SET #disputes = list_append(if_not_exists(#disputes, :empty_disputes), :new_dispute)",
        "SET #disputes = if_not_exists(#disputes, :empty_disputes)",
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_DisputeCreatePreservesOtherResolvedDispute$"],
    ),
    (
        "resolution-open-state-fence",
        "internal/missions/infrastructure/dynamodb/contract_store_dispute_resolution.go",
        '":open":        &types.AttributeValueMemberS{Value: string(domain.DisputeOpen)}',
        '":open":        &types.AttributeValueMemberS{Value: string(domain.DisputeResolved)}',
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_DisputeResolutionRejectsSecondWrite$"],
    ),
    (
        "aggregate-write-dispute-set-fence",
        "internal/missions/infrastructure/dynamodb/contract_store.go",
        'departedSetMatch(contract.Departures(), names, values) + " AND " + disputeSetMatch(contract.Disputes(), names, values)',
        'departedSetMatch(contract.Departures(), names, values)',
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_StaleAggregateWriteCannotEraseCommittedDispute$"],
    ),
    (
        "verdict-dispute-set-fence",
        "internal/missions/infrastructure/dynamodb/contract_store_review.go",
        'departedSetMatch(contract.Departures(), names, values) + " AND " + disputeSetMatch(contract.Disputes(), names, values)',
        'departedSetMatch(contract.Departures(), names, values)',
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_StaleVerdictCannotEraseCommittedDispute$"],
    ),
    (
        "submit-state-regression-fence",
        "internal/missions/infrastructure/dynamodb/contract_store.go",
        'condition += " AND (attribute_not_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress)"',
        'condition += " AND (attribute_not_exists(PK) OR attribute_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress)"',
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_StaleInProgressWriteCannotRegressPendingReview$"],
    ),
    (
        "terminal-state-regression-fence",
        "internal/missions/infrastructure/dynamodb/contract_store.go",
        'condition += " AND (attribute_not_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress OR #state = :stored_pending_validation)"',
        'condition += " AND (attribute_not_exists(PK) OR attribute_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress OR #state = :stored_pending_validation)"',
        ["./tests/integration/infrastructure/dynamodb", "-run", "^TestContractStore_StaleWritesCannotRegressCommittedVerdict$"],
    ),
]


def main():
    results = []
    for name, source_name, original, mutant, test_args in CASES:
        source = ROOT / source_name
        text = source.read_text()
        if text.count(original) != 1:
            raise RuntimeError(f"{name}: expected one exact mutation site, found {text.count(original)}")
        with tempfile.TemporaryDirectory(prefix="bug0077-mutant-") as temp:
            temp_path = Path(temp)
            replacement = temp_path / "mutated.go"
            replacement.write_text(text.replace(original, mutant, 1))
            overlay = temp_path / "overlay.json"
            overlay.write_text(json.dumps({"Replace": {str(source): str(replacement)}}))
            command = ["go", "test", "-count=1", "-overlay", str(overlay), *test_args]
            run = subprocess.run(command, cwd=ROOT, capture_output=True, text=True, timeout=180)
        killed = run.returncode != 0 and "--- FAIL:" in run.stdout + run.stderr
        results.append(f"{name}: {'KILLED' if killed else 'SURVIVED/INVALID'}\n$ {' '.join(command)}\n{run.stdout}{run.stderr}")
    report = "\n".join(results)
    (Path(__file__).parent / "mutation-results.txt").write_text(report)
    print(report)
    if any("SURVIVED/INVALID" in result for result in results):
        raise SystemExit(1)


if __name__ == "__main__":
    main()
