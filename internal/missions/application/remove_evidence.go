package application

import "github.com/hbk/hbk-missions-service/internal/missions/domain"

// RemoveEvidenceHandler orchestrates the evidence-removal use case: an
// authorized caller retracts the stored media object a staged pending
// credit references while the contract is still in progress.
type RemoveEvidenceHandler struct {
	contracts ContractReader
	writer    ContractWriter
	objects   EvidenceObjectRemover
	report    func(error)
}

// NewRemoveEvidenceHandler creates a handler with the required ports.
func NewRemoveEvidenceHandler(contracts ContractReader, writer ContractWriter, objects EvidenceObjectRemover) *RemoveEvidenceHandler {
	return &RemoveEvidenceHandler{contracts: contracts, writer: writer, objects: objects}
}

// WithDeleteFailureReporter registers a callback invoked when the
// post-commit blob delete fails — storage hygiene, never a business
// failure (mirrors the season scheduler error callback).
func (h *RemoveEvidenceHandler) WithDeleteFailureReporter(report func(error)) *RemoveEvidenceHandler {
	h.report = report
	return h
}

// Handle authorizes the caller as a roster member or privileged role,
// validates the object id as a contract-owned media reference, marks the
// staged credit's media as removed and persists it — then deletes the
// stored object. The flag commits first: a delete failure is reported and
// still resolves as success because the persisted flag already blocks
// every read path.
func (h *RemoveEvidenceHandler) Handle(identity domain.CallerIdentity, contractID, objectID string) error {
	contract, err := h.contracts.Get(contractID)
	if err != nil {
		return err
	}

	if !canAdjudicate(identity, contract) {
		return domain.ErrCallerNotAuthorized
	}

	uri, err := domain.NewMediaURI(contract.MediaPrefix()+objectID, contract.ContractID)
	if err != nil {
		return err
	}

	if err := contract.RemoveEvidence(uri); err != nil {
		return err
	}

	if err := h.writer.Save(contract); err != nil {
		return recheckInProgress(h.contracts, contractID, err)
	}

	if err := h.objects.Delete(uri); err != nil && h.report != nil {
		h.report(err)
	}
	return nil
}
