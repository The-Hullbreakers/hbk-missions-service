package application

import "github.com/hbk/hbk-missions-service/internal/missions/domain"

// RequestEvidenceReadHandler issues presigned read grants for stored evidence
// objects. Reviewers may read any contract media; an active roster member may
// read back only the media recorded on a pending credit staged under their
// own recipient.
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
// member ownership gate, so a member sees the same ErrCallerNotAuthorized
// whether a teammate's credit is live or removed. Both member gates run
// before the existence check so members cannot probe stored objects.
func (h *RequestEvidenceReadHandler) Handle(identity domain.CallerIdentity, contractID, mediaURI string) (ReadGrant, error) {
	contract, err := h.contracts.Get(contractID)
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

	// The member path checks ownership before removal state so a member
	// probing a teammate's media sees the same denial whether the credit
	// is live or removed — removal state never leaks across recipients.
	// A member's own removed credit fails ownership too: removed media
	// never qualifies for member readback.
	if !reviewer && !contract.CanReadOwnEvidence(identity, uri) {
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
