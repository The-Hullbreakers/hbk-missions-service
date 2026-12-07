package application

import "github.com/hbk/hbk-missions-service/internal/missions/domain"

// RequestEvidenceReadHandler issues presigned read grants for stored evidence
// objects. Reviewers may read any contract media; an active roster member may
// read back any media attached to the contract's evidence — including
// teammate and team-recipient uploads — in any contract state.
type RequestEvidenceReadHandler struct {
	contracts ContractReader
	objects   EvidenceObjectReader
}

// NewRequestEvidenceReadHandler creates a handler with the required ports.
func NewRequestEvidenceReadHandler(contracts ContractReader, objects EvidenceObjectReader) *RequestEvidenceReadHandler {
	return &RequestEvidenceReadHandler{contracts: contracts, objects: objects}
}

// Handle authorizes the caller as a reviewer or as an active roster member,
// validates that the media reference belongs to the contract and exists, and
// returns a read grant. A reference recorded removed on a pending credit is
// retracted media and resolves ErrEvidenceMediaInvalid — but only after the
// member manifest gate, so a member sees the same ErrCallerNotAuthorized
// whether the reference is unattached or retracted. Both member gates run
// before the existence check so members cannot probe stored objects.
func (h *RequestEvidenceReadHandler) Handle(identity domain.CallerIdentity, contractID, mediaURI string) (ReadGrant, error) {
	// Authorization runs on a strongly consistent read when the store
	// offers one: an eventually-consistent snapshot could predate a
	// committed departure, verdict drop, or removal and still mint a
	// fresh download grant.
	contract, err := reloadContract(h.contracts, contractID)
	if err != nil {
		return ReadGrant{}, err
	}

	reviewer := isReviewer(identity)
	if !reviewer && !contract.CanSubmitEvidence(identity) {
		return ReadGrant{}, domain.ErrCallerNotAuthorized
	}

	uri, err := domain.NewMediaURI(mediaURI, contract.ContractID)
	if err != nil {
		return ReadGrant{}, err
	}

	// The member path checks manifest membership before removal state so a
	// member probing an unattached or retracted reference sees the same
	// denial either way — removal state never leaks. Retracted media is
	// never on the manifest, so member readback of it fails here too.
	if !reviewer && !contract.CanReadContractEvidence(identity, uri) {
		return ReadGrant{}, domain.ErrCallerNotAuthorized
	}

	if contract.EvidenceRemoved(uri) {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	if h.objects == nil {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	exists, err := h.objects.Exists(uri)
	if err != nil {
		return ReadGrant{}, err
	}
	if !exists {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	return h.objects.PresignRead(uri)
}

// isReviewer allows only privileged roles to read evidence media.
func isReviewer(identity domain.CallerIdentity) bool {
	return identity.HasRole("admin") || identity.HasRole("moderator")
}
