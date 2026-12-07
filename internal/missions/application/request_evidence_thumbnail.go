package application

import "github.com/hbk/hbk-missions-service/internal/missions/domain"

// EvidenceThumbnailMaxBytes bounds declared thumbnail uploads — previews
// are small derived images, never full media payloads.
const EvidenceThumbnailMaxBytes int64 = 512 * 1024

// RequestEvidenceThumbnailHandler issues a presigned upload grant for the
// thumbnail derived from a contract-owned media reference. The object key
// is derived server-side through the shared MediaURI.Thumbnail rule;
// clients never name it.
type RequestEvidenceThumbnailHandler struct {
	contracts ContractReader
	presigner EvidenceUploadPresigner
}

// NewRequestEvidenceThumbnailHandler creates a handler with the required
// ports.
func NewRequestEvidenceThumbnailHandler(contracts ContractReader, presigner EvidenceUploadPresigner) *RequestEvidenceThumbnailHandler {
	return &RequestEvidenceThumbnailHandler{contracts: contracts, presigner: presigner}
}

// Handle authorizes and gates exactly like the original upload grant —
// roster member or privileged role, IN_PROGRESS contract — then validates
// the declared parent reference and image content type and returns a grant
// bound to the derived thumbnail key and the thumbnail size bound.
func (h *RequestEvidenceThumbnailHandler) Handle(identity domain.CallerIdentity, contractID, mediaURI, contentType string, sizeBytes int64) (UploadGrant, error) {
	contract, err := h.contracts.Get(contractID)
	if err != nil {
		return UploadGrant{}, err
	}

	if !canAdjudicate(identity, contract) {
		return UploadGrant{}, domain.ErrCallerNotAuthorized
	}

	if contract.State != domain.ContractInProgress {
		return UploadGrant{}, domain.ErrContractNotInProgress
	}

	uri, err := domain.NewMediaURI(mediaURI, contract.ContractID)
	if err != nil {
		return UploadGrant{}, err
	}

	if !domain.AllowedThumbnailType(contentType) {
		return UploadGrant{}, domain.ErrMediaTypeNotAllowed
	}

	if sizeBytes > EvidenceThumbnailMaxBytes {
		return UploadGrant{}, domain.ErrEvidenceUploadTooLarge
	}

	if h.presigner == nil {
		return UploadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	return h.presigner.PresignUpload(string(uri.Thumbnail()), contentType, EvidenceThumbnailMaxBytes)
}
