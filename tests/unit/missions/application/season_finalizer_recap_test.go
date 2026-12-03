package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// recapStageStub is a hand-written double for SeasonRecapStager.
type recapStageStub struct {
	log       *finCallLog
	attempts  []domain.AdjudicationAttempt
	standings [][]domain.Standing
	err       error
}

func (s *recapStageStub) StageRecap(attempt domain.AdjudicationAttempt, standings []domain.Standing) error {
	s.log.add("recap-stage")
	s.attempts = append(s.attempts, attempt)
	s.standings = append(s.standings, standings)
	return s.err
}

// recapCommitStub is a hand-written double for SeasonRecapCommitter.
type recapCommitStub struct {
	log     *finCallLog
	season  domain.Season
	attempt domain.AdjudicationAttempt
	facts   []domain.PlacementFact
	err     error
}

func (s *recapCommitStub) CommitWithRecap(season domain.Season, attempt domain.AdjudicationAttempt, facts []domain.PlacementFact) error {
	s.log.add("recap-commit")
	s.season = season
	s.attempt = attempt
	s.facts = facts
	return s.err
}

func newRecapFinalizer(store *recordingSeasonStateStore, seasonID string,
	log *finCallLog, credits *overallCreditsStub, stage *recapStageStub, commit *recapCommitStub,
	committer *finCommitStub) *application.SeasonFinalizer {
	attempt := finAttempt()
	attempt.ID, attempt.SeasonID = "ADJ#"+seasonID, seasonID
	return application.NewSeasonFinalizer(store,
		&finLockStub{attempt: attempt, log: log},
		&finSnapshotStub{snap: finSnapshot(), log: log},
		&finRosterStub{}, &finStageStub{log: log},
		&finVerifyStub{log: log}, committer).
		WithSeasonRecap(credits, stage, commit)
}

func TestSeasonRecap_OfficialSeasonStagesRecapAndCommitsWithRecap(t *testing.T) {
	// Arrange — official FREEZING season with recap wiring.
	store := newRecordingSeasonStateStore()
	seedSeason(store, domain.NewSeasonWithOfficial("season-1", domain.SeasonStateFreezing, true))
	log := &finCallLog{}
	credits := &overallCreditsStub{
		credits: []domain.MeritCredit{
			{SeasonID: "season-1", Category: "BOUNTY_HUNTING", Track: domain.TrackIndividual, RecipientID: "mira", Amount: 120, ContractID: "c-1", ObjectiveID: "o-1"},
			{SeasonID: "season-1", Category: "RACING", Track: domain.TrackIndividual, RecipientID: "mira", Amount: 80, ContractID: "c-2", ObjectiveID: "o-2"},
			{SeasonID: "season-1", Category: "BOUNTY_HUNTING", Track: domain.TrackIndividual, RecipientID: "kai", Amount: 190, ContractID: "c-3", ObjectiveID: "o-1"},
		},
		completed: map[string]bool{"c-1": true, "c-2": true, "c-3": true},
	}
	stage := &recapStageStub{log: log}
	recapCommit := &recapCommitStub{log: log}
	factStager := &finStageStub{log: log}
	committer := &finCommitStub{log: log}
	attempt := finAttempt()
	attempt.ID, attempt.SeasonID = "ADJ#season-1", "season-1"
	finalizer := application.NewSeasonFinalizer(store,
		&finLockStub{attempt: attempt, log: log},
		&finSnapshotStub{snap: finSnapshot(), log: log},
		&finRosterStub{}, factStager,
		&finVerifyStub{log: log}, committer).
		WithSeasonRecap(credits, stage, recapCommit)

	// Act
	got, err := finalizer.Handle("season-1")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, domain.SeasonStateFinalized, got.State)
	assert.Equal(t, []string{"acquire", "snapshot", "stage", "verify", "recap-stage", "recap-commit"}, log.calls,
		"recap runs after fact verify and replaces the plain commit")
	assert.Equal(t, 1, credits.calls, "overall credits are read once for the recap projection")
	require.Len(t, stage.standings, 1)
	require.Len(t, stage.standings[0], 2, "projection yields one standing per recipient")
	assert.Equal(t, "mira", stage.standings[0][0].RecipientID, "mira leads with 200 merits")
	assert.Equal(t, 200, stage.standings[0][0].Total)
	assert.Equal(t, "kai", stage.standings[0][1].RecipientID)
	assert.Equal(t, 190, stage.standings[0][1].Total)
	assert.Equal(t, stage.attempts[0], recapCommit.attempt)
	assert.Equal(t, factStager.facts[0], recapCommit.facts,
		"recap commit carries the same staged placement facts")
	assert.NotContains(t, log.calls, "commit", "the plain Commit must not run on the recap path")
}

func TestSeasonRecap_UnofficialSeasonKeepsExistingCommit(t *testing.T) {
	// Arrange — practice season with recap wiring still takes the old path.
	store := newRecordingSeasonStateStore()
	seedSeason(store, domain.NewSeasonWithOfficial("practice-1", domain.SeasonStateFreezing, false))
	log := &finCallLog{}
	credits := &overallCreditsStub{}
	stage := &recapStageStub{log: log}
	recapCommit := &recapCommitStub{log: log}
	committer := &finCommitStub{log: log}
	finalizer := newRecapFinalizer(store, "practice-1",
		log, credits, stage, recapCommit, committer)

	// Act
	got, err := finalizer.Handle("practice-1")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, domain.SeasonStateFinalized, got.State)
	assert.Equal(t, []string{"acquire", "snapshot", "stage", "verify", "commit"}, log.calls)
	assert.Zero(t, credits.calls, "unofficial seasons never read recap credits")
	assert.Empty(t, stage.attempts)
	assert.NotContains(t, log.calls, "recap-commit")
}

func TestSeasonRecap_UnwiredFinalizerKeepsExistingCommit(t *testing.T) {
	// Arrange — official season but no recap deps wired.
	store := newRecordingSeasonStateStore()
	seedSeason(store, domain.NewSeasonWithOfficial("season-1", domain.SeasonStateFreezing, true))
	log := &finCallLog{}
	committer := &finCommitStub{log: log}
	finalizer := application.NewSeasonFinalizer(store,
		&finLockStub{attempt: finAttempt(), log: log},
		&finSnapshotStub{snap: finSnapshot(), log: log},
		&finRosterStub{}, &finStageStub{log: log},
		&finVerifyStub{log: log}, committer)

	// Act
	_, err := finalizer.Handle("season-1")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"acquire", "snapshot", "stage", "verify", "commit"}, log.calls)
}

func TestSeasonRecap_CreditsFailureBlocksStageAndCommit(t *testing.T) {
	// Arrange
	store := newRecordingSeasonStateStore()
	seedSeason(store, domain.NewSeasonWithOfficial("season-1", domain.SeasonStateFreezing, true))
	log := &finCallLog{}
	want := errors.New("credits unavailable")
	credits := &overallCreditsStub{err: want}
	stage := &recapStageStub{log: log}
	recapCommit := &recapCommitStub{log: log}
	committer := &finCommitStub{log: log}
	finalizer := newRecapFinalizer(store, "season-1",
		log, credits, stage, recapCommit, committer)

	// Act
	_, err := finalizer.Handle("season-1")

	// Assert
	require.ErrorIs(t, err, want)
	assert.Equal(t, []string{"acquire", "snapshot", "stage", "verify"}, log.calls,
		"a credits failure must prevent recap staging and any commit")
	assert.Empty(t, stage.attempts)
	assert.NotContains(t, log.calls, "recap-commit")
	assert.NotContains(t, log.calls, "commit")
}

func TestSeasonRecap_StageFailureBlocksRecapCommit(t *testing.T) {
	// Arrange
	store := newRecordingSeasonStateStore()
	seedSeason(store, domain.NewSeasonWithOfficial("season-1", domain.SeasonStateFreezing, true))
	log := &finCallLog{}
	want := errors.New("throttled")
	credits := &overallCreditsStub{}
	stage := &recapStageStub{log: log, err: want}
	recapCommit := &recapCommitStub{log: log}
	committer := &finCommitStub{log: log}
	finalizer := newRecapFinalizer(store, "season-1",
		log, credits, stage, recapCommit, committer)

	// Act
	_, err := finalizer.Handle("season-1")

	// Assert
	require.ErrorIs(t, err, want)
	assert.Equal(t, []string{"acquire", "snapshot", "stage", "verify", "recap-stage"}, log.calls)
	assert.NotContains(t, log.calls, "recap-commit", "a staging failure must prevent the recap commit")
	assert.NotContains(t, log.calls, "commit")
}

func TestSeasonRecap_RecapCommitFailurePropagates(t *testing.T) {
	// Arrange
	store := newRecordingSeasonStateStore()
	seedSeason(store, domain.NewSeasonWithOfficial("season-1", domain.SeasonStateFreezing, true))
	log := &finCallLog{}
	want := errors.New("transaction cancelled")
	credits := &overallCreditsStub{}
	stage := &recapStageStub{log: log}
	recapCommit := &recapCommitStub{log: log, err: want}
	committer := &finCommitStub{log: log}
	finalizer := newRecapFinalizer(store, "season-1",
		log, credits, stage, recapCommit, committer)

	// Act
	_, err := finalizer.Handle("season-1")

	// Assert
	require.ErrorIs(t, err, want)
	assert.Equal(t, []string{"acquire", "snapshot", "stage", "verify", "recap-stage", "recap-commit"}, log.calls)
}
