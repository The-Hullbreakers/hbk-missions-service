package dynamodb_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-0080-INF-002: a staged credit whose media was retracted still
// materializes into the ledger on approval — the Removed flag must
// persist on the ledger item so downstream readers know the media is
// gone.
func TestContractStore_SaveApprovedPersistsRemovedFlag(t *testing.T) {
	// Arrange — two media-backed credits; retract one, submit, approve.
	ctx := t.Context()
	client, err := missiondynamo.NewDynamoDBClient(ctx, "us-east-1", dynamodbTestEndpoint())
	require.NoError(t, err)
	err = client.CreateMissionsTable(ctx, "hbk-missions")
	require.NoError(t, err)
	clearMissionsTable(t, ctx, client, "hbk-missions")
	seedActiveSeason(t, client, "hbk-missions", "season-1")
	store := missiondynamo.NewContractStore(client, "hbk-missions")

	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	member, err := domain.NewCallerIdentity("player-1", nil, nil)
	require.NoError(t, err)
	require.NoError(t, contract.Start(member))
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	mediaA, err := domain.NewMediaURI("evidence/contract-1/removed", "contract-1")
	require.NoError(t, err)
	mediaB, err := domain.NewMediaURI("evidence/contract-1/live", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", mediaA, season)
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-2", mediaB, season)
	require.NoError(t, err)
	require.NoError(t, contract.RemoveEvidence(mediaA))
	require.NoError(t, contract.Submit(member))
	require.NoError(t, store.Save(contract))

	// Act — approval materializes both staged credits into the ledger.
	credits, err := contract.Approve()
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(contract, credits))

	// Assert — the retracted credit's ledger item persists Removed.
	var removedConf, liveConf string
	for _, credit := range credits {
		switch credit.MediaURI {
		case mediaA:
			removedConf = credit.ConfirmationID
		case mediaB:
			liveConf = credit.ConfirmationID
		}
	}
	require.NotEmpty(t, removedConf)
	require.NotEmpty(t, liveConf)

	removedItem := ledgerItem(t, client, removedConf)
	require.Equal(t, &types.AttributeValueMemberBOOL{Value: true}, removedItem["Removed"])
	liveItem := ledgerItem(t, client, liveConf)
	_, flagged := liveItem["Removed"]
	require.False(t, flagged)
}

func ledgerItem(t *testing.T, client *missiondynamo.DynamoDBClient, confirmationID string) map[string]types.AttributeValue {
	t.Helper()
	result, err := client.Client().GetItem(t.Context(), &dynamodb.GetItemInput{
		TableName: aws.String("hbk-missions"),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "MERIT_CREDIT"},
			"SK": &types.AttributeValueMemberS{Value: confirmationID},
		},
		ConsistentRead: aws.Bool(true),
	})
	require.NoError(t, err)
	require.NotNil(t, result.Item)
	return result.Item
}
