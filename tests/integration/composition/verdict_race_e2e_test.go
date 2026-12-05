package composition_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	missioncomposition "github.com/hbk/hbk-missions-service/internal/missions/composition"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

type verdictOutcome struct {
	approveStatus int
	rejectStatus  int
}

func raceVerdicts(baseURL, contractID string) verdictOutcome {
	var outcome verdictOutcome
	var wg sync.WaitGroup
	call := func(path string, target *int) {
		defer wg.Done()
		req, err := http.NewRequest(http.MethodPost, baseURL+path, bytes.NewReader([]byte(`{}`)))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", token("mod-1", "moderator"))
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			*target = resp.StatusCode
			resp.Body.Close()
		}
	}
	wg.Add(2)
	go call("/api/v1/missions/contracts/"+contractID+"/approve", &outcome.approveStatus)
	go call("/api/v1/missions/contracts/"+contractID+"/reject", &outcome.rejectStatus)
	wg.Wait()
	return outcome
}

// TEST-E2E-MCF-020-003: opposite moderator verdicts racing at the public API
// produce exactly one committed outcome; a disqualified contract can never
// retain approved ledger credits.
func TestVerdictRaceJourney_OppositeVerdictsCommitExactlyOnce(t *testing.T) {
	// Arrange
	client, table := chg0053Table(t, "e2e-verdict-race")
	seasonStore := missiondynamo.NewSeasonStore(client, table)
	require.NoError(t, seasonStore.Save(domain.NewSeason("season-1", domain.SeasonStateActive)))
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
	media, err := domain.NewMediaURI("evidence/contract-1/unit-1", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", media, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, contract.Submit(member))
	contractStore := missiondynamo.NewContractStore(client, table)
	require.NoError(t, contractStore.Save(contract))
	server, err := missioncomposition.NewServer(missioncomposition.Config{
		TableName:   table,
		DynamoDB:    client,
		UserSession: tokenSession{},
	})
	require.NoError(t, err)
	ts := httptest.NewServer(server)
	defer ts.Close()

	// Act
	outcome := raceVerdicts(ts.URL, "contract-1")

	// Assert
	require.ElementsMatch(t, []int{http.StatusOK, http.StatusUnprocessableEntity},
		[]int{outcome.approveStatus, outcome.rejectStatus})
	stored, err := contractStore.Get("contract-1")
	require.NoError(t, err)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	total := ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1")
	if stored.State == domain.ContractCompleted {
		require.Equal(t, 100, total)
	} else {
		require.Equal(t, domain.ContractDisqualified, stored.State)
		require.Zero(t, total)
	}
}
