package application

import (
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// deleteUnstaged retracts an uploaded object no pending credit references.
// The durable marker is written before the consistent re-read: any credit —
// committed before or racing the marker — referencing the object withdraws
// the marker and aborts the delete, while credit-staging writes carrying the
// transactional marker check conflict once the marker commits. Only when no
// credit references the object does the blob delete run; its failure
// propagates so the caller can retry.
func (h *RemoveEvidenceHandler) deleteUnstaged(contractID string, uri domain.MediaURI) error {
	exists, err := h.objects.Exists(uri)
	if err != nil {
		return err
	}
	if !exists || h.markers == nil {
		return domain.ErrEvidenceMediaInvalid
	}
	if err := h.markers.MarkRetracted(uri); err != nil {
		return err
	}
	fresh, err := reloadContract(h.contracts, contractID)
	if err != nil {
		return err
	}
	for _, credit := range fresh.PendingCredits() {
		if credit.MediaURI != uri || credit.Removed {
			continue
		}
		// A live staged credit owns the object — the tombstone must come
		// down or every later credit-bearing write on this contract
		// conflicts against it. A failed withdraw propagates so the
		// caller can retry instead of leaving a silent write block.
		if err := h.markers.WithdrawRetracted(uri); err != nil {
			return err
		}
		return domain.ErrEvidenceMediaInvalid
	}
	// Every reference is already retracted (or none exists): the URI sits
	// in the durable retraction set so it can never stage again, and the
	// blob delete is the pending cleanup — e.g. the original best-effort
	// delete failed. The marker is withdrawn first: removed credits still
	// carry the URI, so a lingering tombstone would conflict every later
	// credit-bearing write, and a failed withdraw propagates for retry.
	if referenced := retractedReference(fresh, uri); referenced {
		if err := h.markers.WithdrawRetracted(uri); err != nil {
			return err
		}
	}
	return h.objects.Delete(uri)
}

// retractedReference reports whether any pending credit still carries uri
// behind the removed flag — the only case where the tombstone must come
// down before the blob delete.
func retractedReference(contract *domain.MissionContract, uri domain.MediaURI) bool {
	for _, credit := range contract.PendingCredits() {
		if credit.MediaURI == uri && credit.Removed {
			return true
		}
	}
	return false
}
