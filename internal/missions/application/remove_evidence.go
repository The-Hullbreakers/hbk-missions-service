package application

import (
	"errors"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// RemoveEvidenceHandler orchestrates the evidence-removal use case: an
// authorized caller retracts stored media while the contract is still in
// progress — staged media is flagged removed on its pending credits through
// a focused write that survives season finalization, and an uploaded object
// no credit references is tombstoned then deleted outright.
type RemoveEvidenceHandler struct {
	contracts ContractReader
	removals  EvidenceRemovalWriter
	markers   EvidenceRetractionMarker
	objects   EvidenceObjectStore
	report    func(error)
}

// NewRemoveEvidenceHandler creates a handler with the required ports.
func NewRemoveEvidenceHandler(contracts ContractReader, removals EvidenceRemovalWriter, markers EvidenceRetractionMarker, objects EvidenceObjectStore) *RemoveEvidenceHandler {
	return &RemoveEvidenceHandler{contracts: contracts, removals: removals, markers: markers, objects: objects}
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
// the stored object. Media recorded on pending credits is flagged Removed,
// recorded in the durable retraction set, and persisted through the focused
// removal write before the blob delete runs best-effort. An object no
// pending credit references is tombstoned first so a racing confirmation
// conflicts atomically, then deleted.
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
		return h.deleteUnstaged(contractID, uri)
	}

	if err := h.removals.SaveEvidenceRemoval(contract); err != nil {
		if errors.Is(err, domain.ErrContractWriteConflict) {
			return h.retryStaged(identity, contractID, uri)
		}
		return recheckInProgress(h.contracts, contractID, err)
	}

	h.deleteBestEffort(uri)
	return nil
}

// retryStaged reloads the contract once after a fenced-write conflict and
// re-applies the removal against current state — re-checking authority so a
// committed departure still denies the write.
func (h *RemoveEvidenceHandler) retryStaged(identity domain.CallerIdentity, contractID string, uri domain.MediaURI) error {
	fresh, err := reloadContract(h.contracts, contractID)
	if err != nil {
		return err
	}
	if !canAdjudicate(identity, fresh) {
		return domain.ErrCallerNotAuthorized
	}
	if err := fresh.RemoveEvidence(uri); err != nil {
		if errors.Is(err, domain.ErrEvidenceMediaInvalid) {
			return h.deleteUnstaged(contractID, uri)
		}
		return err
	}
	if err := h.removals.SaveEvidenceRemoval(fresh); err != nil {
		return err
	}
	h.deleteBestEffort(uri)
	return nil
}

// deleteBestEffort removes the blob and its derived thumbnail after the
// flag commits; each failure is reported and still resolves as success
// because the persisted flag already blocks every read path.
func (h *RemoveEvidenceHandler) deleteBestEffort(uri domain.MediaURI) {
	for _, key := range []domain.MediaURI{uri, uri.Thumbnail()} {
		if err := h.objects.Delete(key); err != nil && h.report != nil {
			h.report(err)
		}
	}
}
