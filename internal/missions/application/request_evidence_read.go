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
// returns a read grant. A member additionally requires the reference to be
// recorded on a pending credit staged under their own recipient; that gate
// runs before the existence check so members cannot probe stored objects.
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

	if !reviewer && !contract.CanReadOwnEvidence(identity, uri) {
		return ReadGrant{}, domain.ErrCallerNotAuthorized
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
