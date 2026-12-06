package application

import (
	"errors"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// RemoveEvidenceHandler orchestrates the evidence-removal use case: an
// authorized caller retracts stored media while the contract is still in
// progress — staged media is flagged removed on its pending credits, and an
// uploaded object no credit references is deleted outright.
type RemoveEvidenceHandler struct {
	contracts ContractReader
	writer    ContractWriter
	objects   EvidenceObjectStore
	report    func(error)
}

// NewRemoveEvidenceHandler creates a handler with the required ports.
func NewRemoveEvidenceHandler(contracts ContractReader, writer ContractWriter, objects EvidenceObjectStore) *RemoveEvidenceHandler {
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
// validates the object id as a contract-owned media reference, and retracts
// the stored object. Media recorded on pending credits is flagged Removed
// and persisted first — every read path and the submit evidence bar honor
// the flag — then the blob delete runs best-effort because the committed
// flag already blocks reads even when the delete fails. An object no
// pending credit references (an upload never confirmed) has no flag to
// commit, so the delete is the whole operation and its failure propagates.
func (h *RemoveEvidenceHandler) Handle(identity domain.CallerIdentity, contractID, objectID string) error {
	contract, err := h.contracts.Get(contractID)
	if err != nil {
		return err
	}

	if !canAdjudicate(identity, contract) {
		return domain.ErrCallerNotAuthorized
	}

	if h.objects == nil {
		return domain.ErrEvidenceMediaInvalid
	}

	uri, err := domain.NewMediaURI(contract.MediaPrefix()+objectID, contract.ContractID)
	if err != nil {
		return err
	}

	if err := contract.RemoveEvidence(uri); err != nil {
		if !errors.Is(err, domain.ErrEvidenceMediaInvalid) {
			return err
		}
		return h.deleteUnstaged(uri)
	}

	if err := h.writer.Save(contract); err != nil {
		return recheckInProgress(h.contracts, contractID, err)
	}

	h.deleteBestEffort(uri)
	return nil
}

// deleteBestEffort removes the blob after the flag commits; a failure is
// reported and still resolves as success because the persisted flag already
// blocks every read path.
func (h *RemoveEvidenceHandler) deleteBestEffort(uri domain.MediaURI) {
	if err := h.objects.Delete(uri); err != nil && h.report != nil {
		h.report(err)
	}
}

// deleteUnstaged retracts an uploaded object no pending credit references.
// With nothing to flag, the delete is the entire effect — a missing object
// resolves ErrEvidenceMediaInvalid and a failed delete propagates so the
// caller can retry.
func (h *RemoveEvidenceHandler) deleteUnstaged(uri domain.MediaURI) error {
	exists, err := h.objects.Exists(uri)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrEvidenceMediaInvalid
	}
	return h.objects.Delete(uri)
}
