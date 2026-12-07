package application_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// removalJournal records the order of persistence and storage effects so
// tests can prove the flag commits before the blob delete runs.
type removalJournal struct{ events []string }

func (j *removalJournal) record(event string) { j.events = append(j.events, event) }

// journalWriter is a ContractWriter double that journals each Save.
type journalWriter struct {
	journal *removalJournal
	saved   *domain.MissionContract
	err     error
}

func (w *journalWriter) Save(c *domain.MissionContract) error {
	w.journal.record("save")
	if w.err != nil {
		return w.err
	}
	w.saved = c
	return nil
}

// SaveEvidenceRemoval is the focused flag-only write the removal use case
// must prefer over the whole-contract Save.
func (w *journalWriter) SaveEvidenceRemoval(c *domain.MissionContract) error {
	w.journal.record("save-removal")
	if w.err != nil {
		return w.err
	}
	w.saved = c
	return nil
}

// journalMarker is an EvidenceRetractionMarker double that journals each
// mark/withdraw so tests can prove the unstaged-delete protocol order.
type journalMarker struct {
	journal     *removalJournal
	marked      []domain.MediaURI
	withdrawn   []domain.MediaURI
	err         error
	withdrawErr error
}

func (m *journalMarker) MarkRetracted(uri domain.MediaURI) error {
	m.journal.record("mark")
	m.marked = append(m.marked, uri)
	return m.err
}

func (m *journalMarker) WithdrawRetracted(uri domain.MediaURI) error {
	m.journal.record("withdraw")
	m.withdrawn = append(m.withdrawn, uri)
	if m.withdrawErr != nil {
		return m.withdrawErr
	}
	return m.err
}

// journalRemover is an EvidenceObjectStore double that journals each
// Delete and can be armed to fail; stored simulates an uploaded blob that
// no pending credit references. thumbErr arms failures on the derived
// .thumb key only — the failure mode the dual-key cleanup must survive.
type journalRemover struct {
	journal  *removalJournal
	deleted  domain.MediaURI
	deletes  []domain.MediaURI
	calls    int
	stored   bool
	err      error
	thumbErr error
}

func (r *journalRemover) Exists(domain.MediaURI) (bool, error) {
	return r.stored, nil
}

func (r *journalRemover) Delete(uri domain.MediaURI) error {
	r.calls++
	r.deleted = uri
	r.deletes = append(r.deletes, uri)
	r.journal.record("delete")
	if r.thumbErr != nil && strings.HasSuffix(string(uri), ".thumb") {
		return r.thumbErr
	}
	return r.err
}

// flippingStore returns successive contracts on each Get — simulates a
// state flip between the handler's read and its post-failure recheck.
type flippingStore struct {
	contracts []*domain.MissionContract
	calls     int
}

func (s *flippingStore) Get(string) (*domain.MissionContract, error) {
	i := s.calls
	if i >= len(s.contracts) {
		i = len(s.contracts) - 1
	}
	s.calls++
	return s.contracts[i], nil
}

// removedMediaContract builds an IN_PROGRESS contract whose single
// pending credit already carries the removed flag — the shape a prior
// removal leaves behind.
func removedMediaContract() *domain.MissionContract {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	return domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-1", MediaURI: "evidence/contract-1/abc-123",
			ConfirmationID: "conf-1", Removed: true}})
}

// pendingValidationContract builds the state a racing submit leaves
// behind — the shape the post-failure recheck observes.
func pendingValidationContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := stagedMediaContract(t)
	require.NoError(t, contract.Submit(testIdentity(t, "player-1", nil)))
	return contract
}
