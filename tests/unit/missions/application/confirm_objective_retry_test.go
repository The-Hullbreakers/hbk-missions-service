package application_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0081-APP-008: a fenced-write conflict on confirmation reloads the
// contract once and re-runs the whole confirmation — authority, media
// existence, season, and domain transition — against current state.
func TestConfirmObjectiveHandler_RetriesOnceOnWriteConflict(t *testing.T) {
	// Arrange — two fresh snapshots; the first save conflicts.
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	store, uris := storedEvidence("c-1", "e1")
	reader := &sequenceContractStore{contracts: []*domain.MissionContract{
		confirmableContract(t), confirmableContract(t),
	}}
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict}}
	handler := application.NewConfirmObjectiveHandlerWithEvidence(
		reader, writer, fixedSeasonStore{season: season}, store)

	// Act
	credit, err := handler.HandleWithMedia(lifecycleMember(t),
		"contract-1", "obj-a", "unit-1", uris[0], "season-1")

	// Assert
	require.NoError(t, err)
	require.Equal(t, uris[0], string(credit.MediaURI))
	require.Equal(t, 2, writer.calls)
}

// TEST-0081-APP-009: when the reloaded contract can no longer confirm — a
// concurrent write already staged the unit — the retry resolves the domain
// error instead of silently overwriting.
func TestConfirmObjectiveHandler_ConflictRetrySurfacesDomainRejection(t *testing.T) {
	// Arrange — the reloaded contract already carries the unit's credit.
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	store, uris := storedEvidence("c-1", "e1")
	fresh := confirmableContract(t)
	_, err := fresh.ConfirmWithMedia("obj-a", "unit-1",
		domain.MediaURI(uris[0]), season)
	require.NoError(t, err)
	reader := &sequenceContractStore{contracts: []*domain.MissionContract{
		confirmableContract(t), fresh,
	}}
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict}}
	handler := application.NewConfirmObjectiveHandlerWithEvidence(
		reader, writer, fixedSeasonStore{season: season}, store)

	// Act
	_, err = handler.HandleWithMedia(lifecycleMember(t),
		"contract-1", "obj-a", "unit-1", uris[0], "season-1")

	// Assert
	require.Error(t, err)
	require.Equal(t, 1, writer.calls)
}
