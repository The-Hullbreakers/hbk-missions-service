package application

import (
	"errors"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// ReplaceEvidenceHandler orchestrates the evidence-replacement use case: an
// authorized caller attaches a fresh stored object to the staged credit
// whose media was retracted — the credit updates in place, no second credit
// or progress advance, and the old reference stays permanently retracted.
type ReplaceEvidenceHandler struct {
	contracts ContractReader
	writer    ContractWriter
	objects   EvidenceObjectStore
}

// NewReplaceEvidenceHandler creates a handler with the required ports.
func NewReplaceEvidenceHandler(contracts ContractReader, writer ContractWriter, objects EvidenceObjectStore) *ReplaceEvidenceHandler {
	return &ReplaceEvidenceHandler{contracts: contracts, writer: writer, objects: objects}
}

// Handle authorizes the caller as a roster member or privileged role,
// validates the replacement object as a stored contract-owned media
// reference, and persists the in-place credit update. A fenced-write
// conflict reloads the contract once and re-applies against current state.
func (h *ReplaceEvidenceHandler) Handle(identity domain.CallerIdentity, contractID, objectiveID, unitID, mediaURI string) (domain.MeritCredit, error) {
	contract, err := h.contracts.Get(contractID)
	if err != nil {
		return domain.MeritCredit{}, err
	}
	if !canAdjudicate(identity, contract) {
		return domain.MeritCredit{}, domain.ErrCallerNotAuthorized
	}
	if h.objects == nil {
		return domain.MeritCredit{}, domain.ErrEvidenceMediaInvalid
	}
	uri, err := domain.NewMediaURI(mediaURI, contract.ContractID)
	if err != nil {
		return domain.MeritCredit{}, err
	}
	exists, err := h.objects.Exists(uri)
	if err != nil {
		return domain.MeritCredit{}, err
	}
	if !exists {
		return domain.MeritCredit{}, domain.ErrEvidenceMediaInvalid
	}
	credit, err := contract.ReplaceEvidence(objectiveID, unitID, uri)
	if err != nil {
		return domain.MeritCredit{}, err
	}
	if err := h.writer.Save(contract); err != nil {
		if errors.Is(err, domain.ErrContractWriteConflict) {
			return h.retryOnFreshContract(identity, contractID, objectiveID, unitID, uri)
		}
		return domain.MeritCredit{}, err
	}
	return credit, nil
}

// retryOnFreshContract reloads the contract once after a fenced-write
// conflict and re-runs authorization, media validation, and the domain
// transition against current state.
func (h *ReplaceEvidenceHandler) retryOnFreshContract(identity domain.CallerIdentity, contractID, objectiveID, unitID string, uri domain.MediaURI) (domain.MeritCredit, error) {
	fresh, err := reloadContract(h.contracts, contractID)
	if err != nil {
		return domain.MeritCredit{}, err
	}
	if !canAdjudicate(identity, fresh) {
		return domain.MeritCredit{}, domain.ErrCallerNotAuthorized
	}
	exists, err := h.objects.Exists(uri)
	if err != nil {
		return domain.MeritCredit{}, err
	}
	if !exists {
		return domain.MeritCredit{}, domain.ErrEvidenceMediaInvalid
	}
	credit, err := fresh.ReplaceEvidence(objectiveID, unitID, uri)
	if err != nil {
		return domain.MeritCredit{}, err
	}
	if err := h.writer.Save(fresh); err != nil {
		return domain.MeritCredit{}, err
	}
	return credit, nil
}
