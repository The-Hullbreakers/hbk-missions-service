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
	objects   EvidenceObjectExistence
	presigner EvidenceWriteOncePresigner
}

// NewRequestEvidenceThumbnailHandler creates a handler with the required
// ports.
func NewRequestEvidenceThumbnailHandler(contracts ContractReader, objects EvidenceObjectExistence, presigner EvidenceWriteOncePresigner) *RequestEvidenceThumbnailHandler {
	return &RequestEvidenceThumbnailHandler{contracts: contracts, objects: objects, presigner: presigner}
}

// Handle authorizes and gates exactly like the original upload grant —
// roster member or privileged role, IN_PROGRESS contract — then validates
// the declared parent reference and image content type. Before minting the
// grant the parent must satisfy the same media gates a read grant
// enforces: a member may only thumbnail manifest-attached evidence (so
// enumerable media URIs can never overwrite a teammate's derived key),
// retracted media is denied for every caller, the parent object must exist
// in storage, and thumbnails are write-once — a stored .thumb key rejects
// a second grant. The member manifest gate runs before any storage probe
// so members learn nothing about unattached keys; privileged reviewers
// keep upload-url's semantics and bypass the manifest gate only.
func (h *RequestEvidenceThumbnailHandler) Handle(identity domain.CallerIdentity, contractID, mediaURI, contentType string, sizeBytes int64) (UploadGrant, error) {
	// Authorization runs on a strongly consistent read when the store
	// offers one — a stale snapshot could mint a grant against media a
	// committed removal or departure already detached.
	contract, err := reloadContract(h.contracts, contractID)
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
	// A .thumb reference is a reserved derived key — never a valid parent,
	// so thumb-of-thumb chains cannot form.
	if uri.IsThumbnail() {
		return UploadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	if !domain.AllowedThumbnailType(contentType) {
		return UploadGrant{}, domain.ErrMediaTypeNotAllowed
	}

	if sizeBytes > EvidenceThumbnailMaxBytes {
		return UploadGrant{}, domain.ErrEvidenceUploadTooLarge
	}

	// Members see the identical denial for unattached and retracted media
	// — the manifest gate runs before any storage probe. Reviewers bypass
	// the manifest gate (mirroring upload-url) but never the retraction
	// and existence gates.
	if !isReviewer(identity) && !contract.CanReadContractEvidence(identity, uri) {
		return UploadGrant{}, domain.ErrCallerNotAuthorized
	}
	if contract.EvidenceRemoved(uri) {
		return UploadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	if h.objects == nil {
		return UploadGrant{}, domain.ErrEvidenceMediaInvalid
	}
	if err := h.requireWritableThumbnail(uri); err != nil {
		return UploadGrant{}, err
	}

	if h.presigner == nil {
		return UploadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	return h.presigner.PresignUploadOnce(string(uri.Thumbnail()), contentType, EvidenceThumbnailMaxBytes)
}

// requireWritableThumbnail verifies the parent object is stored and the
// derived thumbnail key is still unwritten.
func (h *RequestEvidenceThumbnailHandler) requireWritableThumbnail(uri domain.MediaURI) error {
	exists, err := h.objects.Exists(uri)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrEvidenceMediaInvalid
	}
	taken, err := h.objects.Exists(uri.Thumbnail())
	if err != nil {
		return err
	}
	if taken {
		return domain.ErrEvidenceMediaInvalid
	}
	return nil
}
