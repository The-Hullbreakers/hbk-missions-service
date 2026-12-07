package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-APP-021: removing staged media deletes the derived thumbnail
// key together with the media object — the pair is cleaned as one.
func TestRemoveEvidenceHandler_StagedRemovalDeletesThumbnail(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalMarker{journal: journal}, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.NoError(t, err)
	require.Equal(t, []domain.MediaURI{
		"evidence/contract-1/abc-123",
		"evidence/contract-1/abc-123.thumb",
	}, remover.deletes)
}

// TEST-0085-APP-022: the unstaged path deletes the thumbnail before the
// parent — a thumbnail failure propagates while the parent still exists,
// so the caller's retry can finish the pair.
func TestRemoveEvidenceHandler_UnstagedDeletesThumbnailFirst(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal, stored: true}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalMarker{journal: journal}, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "unstaged")

	// Assert
	require.NoError(t, err)
	require.Equal(t, []domain.MediaURI{
		"evidence/contract-1/unstaged.thumb",
		"evidence/contract-1/unstaged",
	}, remover.deletes)
}

// TEST-0085-APP-023: a thumbnail delete failure on the staged path is
// reported, never a business failure — the committed flag already blocks
// every read of the parent.
func TestRemoveEvidenceHandler_StagedThumbnailDeleteFailureReported(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	broken := errors.New("storage unavailable")
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal, thumbErr: broken}
	var reported []error
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalMarker{journal: journal}, remover).
		WithDeleteFailureReporter(func(err error) { reported = append(reported, err) })

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.NoError(t, err)
	require.Equal(t, []error{broken}, reported)
	require.Equal(t, []domain.MediaURI{
		"evidence/contract-1/abc-123",
		"evidence/contract-1/abc-123.thumb",
	}, remover.deletes)
}

// TEST-0085-APP-024: a thumbnail delete failure on the unstaged path
// propagates while the parent is still stored — a retry finishes the
// pair instead of resolving "not found" over a stranded thumbnail.
func TestRemoveEvidenceHandler_UnstagedThumbnailDeleteFailurePropagates(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	broken := errors.New("storage unavailable")
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal, stored: true, thumbErr: broken}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalMarker{journal: journal}, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "unstaged")

	// Assert
	require.ErrorIs(t, err, broken)
	require.Equal(t, []domain.MediaURI{"evidence/contract-1/unstaged.thumb"}, remover.deletes)
}
