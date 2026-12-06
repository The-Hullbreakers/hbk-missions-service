package application_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// retractedContract returns an IN_PROGRESS contract whose single staged
// credit carries retracted media — the shape a completed removal leaves.
func retractedContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := stagedMediaContract(t)
	uri, err := domain.NewMediaURI("evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, err)
	require.NoError(t, contract.RemoveEvidence(uri))
	return contract
}

// sequenceContractStore serves successive contracts on each read so a test
// can simulate a committed concurrent write between the handler's snapshot
// and its reload.
type sequenceContractStore struct {
	contracts []*domain.MissionContract
	gets      int
}

func (s *sequenceContractStore) Get(string) (*domain.MissionContract, error) {
	return s.next()
}

func (s *sequenceContractStore) GetConsistent(string) (*domain.MissionContract, error) {
	return s.next()
}

func (s *sequenceContractStore) next() (*domain.MissionContract, error) {
	i := s.gets
	if i >= len(s.contracts) {
		i = len(s.contracts) - 1
	}
	s.gets++
	return s.contracts[i], nil
}

// flakyWriter fails the first Save calls with the queued errors, then
// succeeds — simulating a fenced-write conflict resolved by reload.
type flakyWriter struct {
	errs  []error
	calls int
	saved *domain.MissionContract
}

func (w *flakyWriter) Save(c *domain.MissionContract) error {
	w.calls++
	w.saved = c
	if w.calls <= len(w.errs) {
		return w.errs[w.calls-1]
	}
	return nil
}

// SaveEvidenceRemoval mirrors Save so the double satisfies the focused
// removal writer port as well.
func (w *flakyWriter) SaveEvidenceRemoval(c *domain.MissionContract) error {
	return w.Save(c)
}

// TEST-0081-APP-001: a roster member attaches a fresh stored object to the
// staged credit whose media was retracted — the credit records the new
// reference and the flag clears.
func TestReplaceEvidenceHandler_MemberReplacesRetractedMedia(t *testing.T) {
	// Arrange
	contract := retractedContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{
		"evidence/contract-1/def-456": true,
	}}
	writer := &flakyWriter{}
	handler := application.NewReplaceEvidenceHandler(
		fixedContractStore{contract: contract}, writer, store)

	// Act
	credit, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.NoError(t, err)
	require.Equal(t, domain.MediaURI("evidence/contract-1/def-456"), credit.MediaURI)
	require.False(t, credit.Removed)
	require.Equal(t, 1, writer.calls)
	pending := writer.saved.PendingCredits()
	require.Len(t, pending, 1)
	require.Equal(t, domain.MediaURI("evidence/contract-1/def-456"), pending[0].MediaURI)
	require.False(t, pending[0].Removed)
}
