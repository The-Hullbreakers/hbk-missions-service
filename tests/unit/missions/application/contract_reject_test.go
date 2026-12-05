package application_test

import (
	"github.com/stretchr/testify/require"
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

func TestRejectContract_ModeratorDisqualifiesWithoutCredits(t *testing.T) {
	contract := pendingContract(t, 200)
	store := &reviewStore{contract: contract}
	handler := application.NewRejectContractHandler(store, store)

	err := handler.Handle(reviewer(t, "moderator"), "c-1")

	require.NoError(t, err)
	require.False(t, store.saved == nil || store.saved.State != domain.ContractDisqualified)
	require.False(t, store.credits != nil || store.saveCalls != 1)
}

func TestRejectContract_AdminRejects(t *testing.T) {
	contract := pendingContract(t, 0)
	store := &reviewStore{contract: contract}
	handler := application.NewRejectContractHandler(store, store)

	err := handler.Handle(reviewer(t, "admin"), "c-1")

	require.NoError(t, err)
	require.False(t, store.saved == nil || store.saved.State != domain.ContractDisqualified)
}

func TestRejectContract_MemberCannotAdjudicate(t *testing.T) {
	contract := pendingContract(t, 200)
	store := &reviewStore{contract: contract}
	handler := application.NewRejectContractHandler(store, store)

	err := handler.Handle(lifecycleMember(t), "c-1")

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Nil(t, store.saved)
}

func TestRejectContract_RejectsNonPending(t *testing.T) {
	contract := inProgressContract(t)
	store := &reviewStore{contract: contract}
	handler := application.NewRejectContractHandler(store, store)

	err := handler.Handle(reviewer(t, "moderator"), "c-1")

	require.ErrorIs(t, err, domain.ErrContractNotPendingValidation)
}

type rejectWriteSpy struct {
	saved          *domain.MissionContract
	saveCalls      int
	rejectionCalls int
}

func (s *rejectWriteSpy) Save(c *domain.MissionContract) error {
	s.saved = c
	s.saveCalls++
	return nil
}

func (s *rejectWriteSpy) SaveRejected(c *domain.MissionContract) error {
	s.saved = c
	s.rejectionCalls++
	return nil
}

// TEST-APP-MCF-020-001: rejection commits through the focused verdict writer
// so persistence can enforce the pending-state fence atomically.
func TestRejectContract_UsesFocusedRejectionWriter(t *testing.T) {
	// Arrange
	contract := pendingContract(t, 200)
	reader := &reviewStore{contract: contract}
	writer := &rejectWriteSpy{}
	handler := application.NewRejectContractHandler(reader, writer)

	// Act
	err := handler.Handle(reviewer(t, "moderator"), "c-1")

	// Assert
	require.NoError(t, err)
	require.Equal(t, 1, writer.rejectionCalls)
	require.Zero(t, writer.saveCalls, "rejection must not use the unfenced generic save")
	require.NotNil(t, writer.saved)
	require.Equal(t, domain.ContractDisqualified, writer.saved.State)
}
