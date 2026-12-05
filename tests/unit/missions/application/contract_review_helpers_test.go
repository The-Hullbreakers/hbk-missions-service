package application_test

import (
	"github.com/stretchr/testify/require"
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// reviewStore records every write variant so tests can assert which port was
// used — Save (state only) or SaveApproved (transactional adjudication).
type reviewStore struct {
	contract  *domain.MissionContract
	saved     *domain.MissionContract
	credits   []domain.MeritCredit
	saveCalls int
}

func (s *reviewStore) Get(string) (*domain.MissionContract, error) { return s.contract, nil }
func (s *reviewStore) Save(c *domain.MissionContract) error {
	s.saved = c
	s.saveCalls++
	return nil
}
func (s *reviewStore) SaveApproved(c *domain.MissionContract, credits []domain.MeritCredit) error {
	s.saved = c
	s.credits = credits
	return nil
}
func (s *reviewStore) SaveRejected(c *domain.MissionContract) error {
	return s.Save(c)
}
func (s *reviewStore) SaveNewDispute(c *domain.MissionContract, _ string) error {
	return s.Save(c)
}
func (s *reviewStore) SaveResolvedDispute(c *domain.MissionContract, _, _ string) error {
	return s.Save(c)
}

// reviewer builds an adjudicator identity with privileged roles.
func reviewer(t *testing.T, roles ...string) domain.CallerIdentity {
	t.Helper()
	id, err := domain.NewCallerIdentity("mod-1", roles, nil)
	require.NoError(t, err)
	return id
}

// inProgressContract starts the lifecycle fixture so Submit is legal.
func inProgressContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := lifecycleFixture(t, []domain.Objective{
		domain.NewObjectiveNamed("obj-a", "obj-a", "", "BOUNTY", 10, 0, 0),
	})
	err := contract.Start(lifecycleMember(t))
	require.NoError(t, err)
	return contract
}

// inProgressContractWithEvidence starts the lifecycle fixture and stages one
// media-backed credit so Submit satisfies the evidence requirement.
func inProgressContractWithEvidence(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := inProgressContract(t)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	media, err := domain.NewMediaURI("evidence/"+contract.ContractID+"/u1", contract.ContractID)
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("obj-a", "u1", media, season)
	require.NoError(t, err)
	return contract
}

// pendingContract submits an in-progress contract with one confirmed unit.
func pendingContract(t *testing.T, reward int) *domain.MissionContract {
	t.Helper()
	contract := rewardedLifecycleFixture(t, reward)
	member := lifecycleMember(t)
	err := contract.Start(member)
	require.NoError(t, err)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	media, err := domain.NewMediaURI("evidence/"+contract.ContractID+"/u1", contract.ContractID)
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("obj-a", "u1", media, season)
	require.NoError(t, err)
	err = contract.Submit(member)
	require.NoError(t, err)
	return contract
}
