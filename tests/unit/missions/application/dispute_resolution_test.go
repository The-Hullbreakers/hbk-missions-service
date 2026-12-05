package application_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

type resolutionWriteSpy struct {
	saveCalls       int
	resolutionCalls int
	disputeID       string
	resolvedBy      string
}

func (s *resolutionWriteSpy) Save(*domain.MissionContract) error {
	s.saveCalls++
	return nil
}

func (s *resolutionWriteSpy) SaveResolvedDispute(_ *domain.MissionContract, disputeID, resolvedBy string) error {
	s.resolutionCalls++
	s.disputeID = disputeID
	s.resolvedBy = resolvedBy
	return nil
}

// TEST-APP-MCF-024-002: resolution commits through a focused write so a stale
// moderator snapshot cannot overwrite unrelated contract mutations.
func TestResolveDispute_UsesFocusedResolutionWriter(t *testing.T) {
	// Arrange
	contract := inProgressContract(t)
	member := lifecycleMember(t)
	dispute, err := contract.RaiseDispute(member, "obj-a", "contested")
	require.NoError(t, err)
	reader := &reviewStore{contract: contract}
	writer := &resolutionWriteSpy{}
	handler := application.NewResolveDisputeHandler(reader, writer)

	// Act
	err = handler.Handle(reviewer(t, "moderator"), contract.ContractID, dispute.DisputeID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, 1, writer.resolutionCalls)
	require.Equal(t, dispute.DisputeID, writer.disputeID)
	require.Equal(t, "mod-1", writer.resolvedBy)
	require.Zero(t, writer.saveCalls, "resolution must not use the overwrite-prone generic save")
}
