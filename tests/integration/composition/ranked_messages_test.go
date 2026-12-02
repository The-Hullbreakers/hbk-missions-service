package composition_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	missioncomposition "github.com/hbk/hbk-missions-service/internal/missions/composition"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// rankedTestSession derives the caller from the Bearer token so one server
// can serve admin finalize calls and member ranked-message calls. Tokens
// prefixed "admin-" also carry the admin role claim.
type rankedTestSession struct{}

var _ = rankedTestSession{}

func (rankedTestSession) GetUserIDFromHeader(header string) (string, map[string]any, error) {
	if !strings.HasPrefix(header, "Bearer ") {
		return "", nil, errors.New("unauthorized")
	}
	user := strings.TrimPrefix(header, "Bearer ")
	roles := []any{"member"}
	if strings.HasPrefix(user, "admin-") {
		roles = append(roles, "admin")
	}
	return user, map[string]any{"roles": roles}, nil
}

func (rankedTestSession) HasRole(claims map[string]any, role string) bool {
	raw, _ := claims["roles"].([]any)
	for _, r := range raw {
		if r == role {
			return true
		}
	}
	return false
}

type rankedJourney struct {
	server *httptest.Server
	client *missiondynamo.DynamoDBClient
	table  string
}

func newRankedJourney(t *testing.T) *rankedJourney {
	t.Helper()
	ctx := context.Background()
	client, err := missiondynamo.NewDynamoDBClient(ctx, "us-east-1", dynamodbTestEndpoint())
	require.NoError(t, err)
	table := fmt.Sprintf("hbk-chg0070-http-%d", time.Now().UnixNano())
	require.NoError(t, client.CreateMissionsTable(ctx, table))
	server, err := missioncomposition.NewServer(missioncomposition.Config{
		TableName:        table,
		DynamoDB:         client,
		UseExistingTable: true,
		UserSession:      rankedTestSession{},
	})
	require.NoError(t, err)
	return &rankedJourney{server: httptest.NewServer(server), client: client, table: table}
}

func (j *rankedJourney) do(t *testing.T, method, path, token string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, j.server.URL+path, nil)
	require.NoError(t, err)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	return response
}

func (j *rankedJourney) getMessages(t *testing.T, token string) (int, map[string]any, http.Header) {
	t.Helper()
	response := j.do(t, http.MethodGet, "/api/v1/missions/ranked-messages", token)
	defer response.Body.Close()
	var body map[string]any
	if response.StatusCode == http.StatusOK {
		require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	}
	return response.StatusCode, body, response.Header
}

func (j *rankedJourney) freezeOfficialSeason(t *testing.T, seasonID string) {
	t.Helper()
	seasons := missiondynamo.NewSeasonStore(j.client, j.table)
	require.NoError(t, seasons.Save(domain.NewSeasonWithOfficial(seasonID, domain.SeasonStateFreezing, true)))
}

func (j *rankedJourney) credit(t *testing.T, seasonID, recipient, contractID string, amount int) {
	t.Helper()
	ledger := missiondynamo.NewMeritLedgerStore(j.client, j.table)
	require.NoError(t, ledger.Save(domain.MeritCredit{
		SeasonID: seasonID, Category: "BOUNTY_HUNTING", Track: domain.TrackIndividual,
		RecipientID: recipient, Amount: amount, ContractID: contractID,
		ObjectiveID: "o-1", UnitID: "unit-" + contractID, ConfirmationID: "conf-" + contractID,
	}))
}

func (j *rankedJourney) finalize(t *testing.T, seasonID string) {
	t.Helper()
	response := j.do(t, http.MethodPost, "/api/v1/missions/seasons/"+seasonID+"/finalize", "admin-1")
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode, "finalize must succeed through the real pipeline")
}

func TestRankedMessages_JourneyFromFinalizeToAcknowledgement(t *testing.T) {
	// Arrange — official FREEZING season; kai leads with 200, mira 150.
	j := newRankedJourney(t)
	defer j.server.Close()
	j.freezeOfficialSeason(t, "season-r1")
	j.credit(t, "season-r1", "kai", "c-kai", 200)
	j.credit(t, "season-r1", "mira", "c-mira", 150)
	_, err := j.client.Client().PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: aws.String(j.table),
		Item: map[string]types.AttributeValue{
			"PK":    &types.AttributeValueMemberS{Value: "CONTRACT"},
			"SK":    &types.AttributeValueMemberS{Value: "c-kai"},
			"State": &types.AttributeValueMemberS{Value: string(domain.ContractCompleted)},
		},
	})
	require.NoError(t, err)
	j.finalize(t, "season-r1")

	// Act + Assert — kai sees recap then intro with real projected values.
	status, body, header := j.getMessages(t, "kai")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "private, no-store", header.Get("Cache-Control"))
	messages, ok := body["messages"].([]any)
	require.True(t, ok)
	require.Len(t, messages, 2)
	recap := messages[0].(map[string]any)
	assert.Equal(t, "season-recap:season-r1", recap["id"])
	assert.Equal(t, "season_recap", recap["kind"])
	assert.Equal(t, "season-r1", recap["season_id"])
	assert.Equal(t, float64(1), recap["rank"])
	assert.Equal(t, float64(200), recap["merits"])
	assert.Equal(t, float64(2), recap["participants"])
	intro := messages[1].(map[string]any)
	assert.Equal(t, "ranked-intro.v1", intro["id"])
	assert.Equal(t, "intro", intro["kind"])

	// Act + Assert — an unranked member sees only the intro.
	status, body, _ = j.getMessages(t, "ghost")
	require.Equal(t, http.StatusOK, status)
	ghostMessages := body["messages"].([]any)
	require.Len(t, ghostMessages, 1)
	assert.Equal(t, "ranked-intro.v1", ghostMessages[0].(map[string]any)["id"])

	// Act + Assert — kai acknowledges the recap: 204, then the list drops it.
	ack := j.do(t, http.MethodPut, "/api/v1/missions/ranked-messages/season-recap:season-r1/acknowledgement", "kai")
	ack.Body.Close()
	require.Equal(t, http.StatusNoContent, ack.StatusCode)
	ackAgain := j.do(t, http.MethodPut, "/api/v1/missions/ranked-messages/season-recap:season-r1/acknowledgement", "kai")
	ackAgain.Body.Close()
	require.Equal(t, http.StatusNoContent, ackAgain.StatusCode, "repeat ack is idempotent")

	status, body, _ = j.getMessages(t, "kai")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, body["messages"].([]any), 1, "acknowledged recap is gone, intro remains")
	assert.Equal(t, "ranked-intro.v1", body["messages"].([]any)[0].(map[string]any)["id"])

	// Act + Assert — ghost cannot acknowledge a recap it does not hold.
	foreign := j.do(t, http.MethodPut, "/api/v1/missions/ranked-messages/season-recap:season-r1/acknowledgement", "ghost")
	foreign.Body.Close()
	require.Equal(t, http.StatusNotFound, foreign.StatusCode)

	// Act + Assert — unknown ID is 404 and missing auth is 401.
	unknown := j.do(t, http.MethodPut, "/api/v1/missions/ranked-messages/bogus/acknowledgement", "kai")
	unknown.Body.Close()
	require.Equal(t, http.StatusNotFound, unknown.StatusCode)
	status, _, _ = j.getMessages(t, "")
	require.Equal(t, http.StatusUnauthorized, status)
}

func TestRankedMessages_SuccessorRecapHidesOlderAndStaysAckable(t *testing.T) {
	// Arrange — player-1 ranked in season-a; season-b finalizes newer and
	// empty, so the latest recap exposes no placement for player-1.
	j := newRankedJourney(t)
	defer j.server.Close()
	j.freezeOfficialSeason(t, "season-a")
	j.credit(t, "season-a", "player-1", "c-a", 100)
	j.finalize(t, "season-a")
	j.freezeOfficialSeason(t, "season-b")
	j.finalize(t, "season-b")

	// Act + Assert — no fallback to the older recap.
	status, body, _ := j.getMessages(t, "player-1")
	require.Equal(t, http.StatusOK, status)
	messages := body["messages"].([]any)
	require.Len(t, messages, 1, "latest empty recap suppresses the older ranked one")
	assert.Equal(t, "ranked-intro.v1", messages[0].(map[string]any)["id"])

	// Act + Assert — the older published recap remains acknowledgeable.
	older := j.do(t, http.MethodPut, "/api/v1/missions/ranked-messages/season-recap:season-a/acknowledgement", "player-1")
	older.Body.Close()
	require.Equal(t, http.StatusNoContent, older.StatusCode)
}

func TestRankedMessages_FreshMemberSeesIntroThenEmpty(t *testing.T) {
	// Arrange — no seasons finalized at all.
	j := newRankedJourney(t)
	defer j.server.Close()

	// Act + Assert — fresh member sees only the intro.
	status, body, _ := j.getMessages(t, "new-player")
	require.Equal(t, http.StatusOK, status)
	messages := body["messages"].([]any)
	require.Len(t, messages, 1)
	assert.Equal(t, "ranked-intro.v1", messages[0].(map[string]any)["id"])

	// Act + Assert — acknowledging the intro empties the list.
	ack := j.do(t, http.MethodPut, "/api/v1/missions/ranked-messages/ranked-intro.v1/acknowledgement", "new-player")
	ack.Body.Close()
	require.Equal(t, http.StatusNoContent, ack.StatusCode)
	status, body, _ = j.getMessages(t, "new-player")
	require.Equal(t, http.StatusOK, status)
	assert.Empty(t, body["messages"].([]any), "fully acknowledged member sees an empty list")
}
