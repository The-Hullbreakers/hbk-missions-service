package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-DOM-MCF-024-001: one open dispute cannot be replaced by a duplicate
// create for the same contract/objective/member key.
func TestRaiseDispute_DuplicateOpenRejected(t *testing.T) {
	// Arrange
	contract := startedContractFixture(t)
	member := contractMember(t, "player-1")
	original, err := contract.RaiseDispute(member, "obj-a", "first reason")
	require.NoError(t, err)

	// Act
	_, err = contract.RaiseDispute(member, "obj-a", "replacement reason")

	// Assert
	require.ErrorIs(t, err, domain.ErrDisputeAlreadyExists)
	disputes := contract.Disputes()
	require.Len(t, disputes, 1)
	require.Equal(t, original.Reason, disputes[0].Reason)
	require.Equal(t, domain.DisputeOpen, disputes[0].State)
}

// A resolved dispute is immutable: the author cannot reopen it or erase the
// moderator attribution through another create.
func TestRaiseDispute_DuplicateResolvedRejected(t *testing.T) {
	// Arrange
	contract := startedContractFixture(t)
	member := contractMember(t, "player-1")
	dispute, err := contract.RaiseDispute(member, "obj-a", "first reason")
	require.NoError(t, err)
	require.NoError(t, contract.ResolveDispute(dispute.DisputeID, "moderator-1"))

	// Act
	_, err = contract.RaiseDispute(member, "obj-a", "replacement reason")

	// Assert
	require.ErrorIs(t, err, domain.ErrDisputeAlreadyExists)
	disputes := contract.Disputes()
	require.Len(t, disputes, 1)
	require.Equal(t, domain.DisputeResolved, disputes[0].State)
	require.Equal(t, "moderator-1", disputes[0].ResolvedBy)
	require.Equal(t, "first reason", disputes[0].Reason)
}
