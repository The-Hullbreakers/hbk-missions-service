package dynamodb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

type recapPipeline struct {
	client     *missiondynamo.DynamoDBClient
	table      string
	seasons    *missiondynamo.SeasonStore
	ledger     *missiondynamo.MeritLedgerStore
	recapFinal *application.SeasonFinalizer
	plainFinal *application.SeasonFinalizer
	reader     *missiondynamo.RankedMessageStore
}

func newRecapPipeline(t *testing.T) *recapPipeline {
	t.Helper()
	client, table := recapTableFixture(t)
	seasons := missiondynamo.NewSeasonStore(client, table)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	lock := missiondynamo.NewAdjudicationLock(client, table)
	snapshots := missiondynamo.NewAdjudicationSnapshotReader(client, table)
	rosters := missiondynamo.NewCreditedRosterReader(client, table)
	factStager := missiondynamo.NewPlacementFactStager(client, table)
	verifier := missiondynamo.NewStagedFactVerifier(client, table)
	committer := missiondynamo.NewFinalizationCommitter(client, table)
	recapStager := missiondynamo.NewSeasonRecapStager(client, table)
	credits := missiondynamo.NewOverallCreditsReader(client, table)
	recapFinal := application.NewSeasonFinalizer(seasons, lock, snapshots, rosters, factStager, verifier, committer).
		WithSeasonRecap(credits, recapStager, committer)
	plainFinal := application.NewSeasonFinalizer(seasons, lock, snapshots, rosters, factStager, verifier, committer)
	return &recapPipeline{
		client: client, table: table, seasons: seasons, ledger: ledger,
		recapFinal: recapFinal, plainFinal: plainFinal,
		reader: missiondynamo.NewRankedMessageStore(client, table),
	}
}

func (p *recapPipeline) credit(t *testing.T, seasonID, recipient, contractID, objectiveID string, amount int) {
	t.Helper()
	require.NoError(t, p.ledger.Save(domain.MeritCredit{
		SeasonID: seasonID, Category: "BOUNTY_HUNTING", Track: domain.TrackIndividual,
		RecipientID: recipient, Amount: amount, ContractID: contractID,
		ObjectiveID: objectiveID, UnitID: "unit-" + contractID, ConfirmationID: "conf-" + contractID,
	}))
}

func (p *recapPipeline) completeContract(t *testing.T, contractID string) {
	t.Helper()
	_, err := p.client.Client().PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: aws.String(p.table),
		Item: map[string]types.AttributeValue{
			"PK":    &types.AttributeValueMemberS{Value: "CONTRACT"},
			"SK":    &types.AttributeValueMemberS{Value: contractID},
			"State": &types.AttributeValueMemberS{Value: string(domain.ContractCompleted)},
		},
	})
	require.NoError(t, err)
}

func (p *recapPipeline) freezeOfficial(t *testing.T, seasonID string) {
	t.Helper()
	require.NoError(t, p.seasons.Save(domain.NewSeasonWithOfficial(seasonID, domain.SeasonStateFreezing, true)))
}

func TestSeasonRecap_FinalizePublishesProjectedPlacement(t *testing.T) {
	// Arrange — official FREEZING season; kai and mira tie on 200 merits and
	// kai wins the completed-contract tie-break; lena trails at 150.
	p := newRecapPipeline(t)
	p.freezeOfficial(t, "season-1")
	p.credit(t, "season-1", "kai", "c-kai", "o-1", 200)
	p.credit(t, "season-1", "mira", "c-mira-1", "o-1", 100)
	p.credit(t, "season-1", "mira", "c-mira-2", "o-2", 100)
	p.credit(t, "season-1", "lena", "c-lena", "o-3", 150)
	p.completeContract(t, "c-kai")

	// Act
	finalized, err := p.recapFinal.Handle("season-1")

	// Assert — the recap commit ran inside finalization.
	require.NoError(t, err)
	assert.Equal(t, domain.SeasonStateFinalized, finalized.State)

	ctx := context.Background()
	latest, err := p.reader.LatestRecapSeason(ctx)
	require.NoError(t, err)
	assert.Equal(t, "season-1", latest)

	kai, err := p.reader.PublishedRecapPlacement(ctx, "season-1", "kai")
	require.NoError(t, err)
	require.NotNil(t, kai)
	assert.Equal(t, application.SeasonRecapPlacement{Rank: 1, Merits: 200, Participants: 3}, *kai)

	mira, err := p.reader.PublishedRecapPlacement(ctx, "season-1", "mira")
	require.NoError(t, err)
	require.NotNil(t, mira)
	assert.Equal(t, application.SeasonRecapPlacement{Rank: 2, Merits: 200, Participants: 3}, *mira,
		"kai's completed contract wins the tie over mira's extra objective")

	lena, err := p.reader.PublishedRecapPlacement(ctx, "season-1", "lena")
	require.NoError(t, err)
	require.NotNil(t, lena)
	assert.Equal(t, 3, lena.Rank)
	assert.Equal(t, 150, lena.Merits)
	assert.Equal(t, 3, lena.Participants)

	ghost, err := p.reader.PublishedRecapPlacement(ctx, "season-1", "ghost")
	require.NoError(t, err)
	assert.Nil(t, ghost, "unranked callers hold no placement")
}

func TestSeasonRecap_PreCommitRetryResumesIdenticalProjection(t *testing.T) {
	// Arrange — a finalize attempt crashed after staging only kai's row. The
	// stored lock/cutoff and fenced credit inputs make the retry derive the
	// same projection, so replaying the row is a no-op rather than a conflict.
	p := newRecapPipeline(t)
	p.freezeOfficial(t, "season-retry")
	p.credit(t, "season-retry", "kai", "c-kai", "o-1", 200)
	p.credit(t, "season-retry", "mira", "c-mira", "o-1", 150)
	p.completeContract(t, "c-kai")
	ctx := context.Background()
	lock := missiondynamo.NewAdjudicationLock(p.client, p.table)
	attempt, err := lock.Acquire("season-retry")
	require.NoError(t, err)
	creditsReader := missiondynamo.NewOverallCreditsReader(p.client, p.table)
	credits, completed, err := creditsReader.ListOverallCredits("season-retry")
	require.NoError(t, err)
	standings := domain.ProjectOverallStandings(credits, completed, "season-retry")
	require.Len(t, standings, 2)
	stager := missiondynamo.NewSeasonRecapStager(p.client, p.table)
	require.NoError(t, stager.StageRecap(attempt, standings))
	_, err = p.client.Client().DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(p.table),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "RECAP#season-retry"},
			"SK": &types.AttributeValueMemberS{Value: recapSK(attempt, "mira")},
		},
	})
	require.NoError(t, err, "simulate a crash after only kai's row was staged")

	// Act — resume the same locked attempt through the real finalizer.
	_, err = p.recapFinal.Handle("season-retry")

	// Assert — the partially staged snapshot completes unchanged.
	require.NoError(t, err)
	kai, err := p.reader.PublishedRecapPlacement(ctx, "season-retry", "kai")
	require.NoError(t, err)
	require.NotNil(t, kai)
	assert.Equal(t, application.SeasonRecapPlacement{Rank: 1, Merits: 200, Participants: 2}, *kai)
	mira, err := p.reader.PublishedRecapPlacement(ctx, "season-retry", "mira")
	require.NoError(t, err)
	require.NotNil(t, mira)
	assert.Equal(t, 2, mira.Rank)
	assert.Equal(t, 150, mira.Merits)
}

func TestSeasonRecap_LatestPublishedRecapWins(t *testing.T) {
	// Arrange — two official seasons finalized in order; the newer recap is
	// empty while the older one ranks player-1.
	p := newRecapPipeline(t)
	p.freezeOfficial(t, "season-old")
	p.credit(t, "season-old", "player-1", "c-old", "o-1", 100)
	_, err := p.recapFinal.Handle("season-old")
	require.NoError(t, err)
	p.freezeOfficial(t, "season-new")
	_, err = p.recapFinal.Handle("season-new")
	require.NoError(t, err)

	// Act + Assert — only the newest recap is "latest"; the older placement
	// stays resolvable for acknowledgement.
	ctx := context.Background()
	latest, err := p.reader.LatestRecapSeason(ctx)
	require.NoError(t, err)
	assert.Equal(t, "season-new", latest, "newest cutoff wins, not lexicographic order")

	placement, err := p.reader.PublishedRecapPlacement(ctx, "season-new", "player-1")
	require.NoError(t, err)
	assert.Nil(t, placement, "empty newest recap exposes no placement")

	older, err := p.reader.PublishedRecapPlacement(ctx, "season-old", "player-1")
	require.NoError(t, err)
	require.NotNil(t, older, "older published recaps remain resolvable")
	assert.Equal(t, 100, older.Merits)
}

func TestSeasonRecap_ConstantSizeCommitWithManyPlayers(t *testing.T) {
	// Arrange — 120 ranked recipients exceed the 100-item transaction bound;
	// the recap commit must still be constant-size.
	p := newRecapPipeline(t)
	p.freezeOfficial(t, "season-big")
	for i := 1; i <= 120; i++ {
		p.credit(t, "season-big", fmt.Sprintf("player-%03d", i),
			fmt.Sprintf("c-%03d", i), "o-1", i)
	}

	// Act
	_, err := p.recapFinal.Handle("season-big")

	// Assert
	require.NoError(t, err, "commit stays constant-size regardless of players")
	ctx := context.Background()
	top, err := p.reader.PublishedRecapPlacement(ctx, "season-big", "player-120")
	require.NoError(t, err)
	require.NotNil(t, top)
	assert.Equal(t, 1, top.Rank, "highest merits ranks first")
	assert.Equal(t, 120, top.Merits)
	assert.Equal(t, 120, top.Participants)
	last, err := p.reader.PublishedRecapPlacement(ctx, "season-big", "player-001")
	require.NoError(t, err)
	require.NotNil(t, last)
	assert.Equal(t, 120, last.Rank)
	assert.Equal(t, 1, last.Merits)
}

func TestSeasonRecap_PlainCommitAndUnofficialWriteNoRecap(t *testing.T) {
	// Arrange — an official season finalized without recap wiring (legacy
	// path) and an unofficial season finalized with wiring.
	p := newRecapPipeline(t)
	p.freezeOfficial(t, "season-legacy")
	p.credit(t, "season-legacy", "player-1", "c-1", "o-1", 100)
	_, err := p.plainFinal.Handle("season-legacy")
	require.NoError(t, err)
	require.NoError(t, p.seasons.Save(domain.NewSeasonWithOfficial("season-practice", domain.SeasonStateFreezing, false)))
	p.credit(t, "season-practice", "player-1", "c-2", "o-1", 100)
	_, err = p.recapFinal.Handle("season-practice")
	require.NoError(t, err)

	// Act + Assert — neither produced a published recap.
	ctx := context.Background()
	latest, err := p.reader.LatestRecapSeason(ctx)
	require.NoError(t, err)
	assert.Empty(t, latest, "unwired and unofficial finalizes write no recap marker")
}
