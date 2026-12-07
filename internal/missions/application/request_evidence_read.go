package application

import "github.com/hbk/hbk-missions-service/internal/missions/domain"

// Evidence media read variants: "original" is the stored object itself —
// the default when the caller omits variant — and "thumbnail" is the
// derived preview at the shared .thumb key. Every gate is evaluated on
// the parent media reference; only the existence check, the stat, and the
// presigned GET differ per variant.
const (
	EvidenceVariantOriginal  = "original"
	EvidenceVariantThumbnail = "thumbnail"
)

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

// Handle is the original-variant read grant — identical to calling
// HandleWithVariant with an empty variant.
func (h *RequestEvidenceReadHandler) Handle(identity domain.CallerIdentity, contractID, mediaURI string) (ReadGrant, error) {
	return h.HandleWithVariant(identity, contractID, mediaURI, "")
}

// HandleWithVariant authorizes the caller as a reviewer or as an active
// roster member, validates that the media reference belongs to the contract,
// and returns a read grant for the requested variant. Every authorization
// gate — caller authority, the member manifest gate, and the retraction
// check — is evaluated on the parent reference with identical semantics for
// both variants: the member gates run before existence checks so members
// cannot probe stored objects, and a member sees the same
// ErrCallerNotAuthorized whether the reference is unattached or retracted.
// For the thumbnail variant the derived key must exist — a missing thumbnail
// resolves ErrEvidenceMediaInvalid so clients can fall back to the original —
// and the grant carries the parent's content type as media_kind when the
// store reports it.
func (h *RequestEvidenceReadHandler) HandleWithVariant(identity domain.CallerIdentity, contractID, mediaURI, variant string) (ReadGrant, error) {
	if variant == "" {
		variant = EvidenceVariantOriginal
	}
	if variant != EvidenceVariantOriginal && variant != EvidenceVariantThumbnail {
		return ReadGrant{}, domain.ErrInvalidEvidenceVariant
	}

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
	// never on the manifest, so member readback of it fails here too. The
	// thumbnail is never a manifest entry: the gate always sees the parent.
	if !reviewer && !contract.CanReadContractEvidence(identity, uri) {
		return ReadGrant{}, domain.ErrCallerNotAuthorized
	}

	if contract.EvidenceRemoved(uri) {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	// A derived .thumb reference is never a readable media_uri: variant
	// selection already derives it, and accepting it as the parent would
	// run retraction and existence checks against the wrong key.
	if uri.IsThumbnail() {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	if h.objects == nil {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}

	if variant == EvidenceVariantThumbnail {
		return h.thumbnailGrant(uri)
	}
	return h.originalGrant(uri)
}

// originalGrant issues the read grant for the stored object itself.
func (h *RequestEvidenceReadHandler) originalGrant(uri domain.MediaURI) (ReadGrant, error) {
	exists, err := h.objects.Exists(uri)
	if err != nil {
		return ReadGrant{}, err
	}
	if !exists {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}
	return h.objects.PresignRead(uri)
}

// thumbnailGrant issues the read grant for the derived thumbnail key and
// fills media_kind from the parent's stored metadata when the store reports
// it; a missing parent stat simply omits the field.
func (h *RequestEvidenceReadHandler) thumbnailGrant(uri domain.MediaURI) (ReadGrant, error) {
	exists, err := h.objects.Exists(uri.Thumbnail())
	if err != nil {
		return ReadGrant{}, err
	}
	if !exists {
		return ReadGrant{}, domain.ErrEvidenceMediaInvalid
	}
	grant, err := h.objects.PresignRead(uri.Thumbnail())
	if err != nil {
		return ReadGrant{}, err
	}
	if statter, ok := h.objects.(EvidenceObjectStatter); ok {
		// media_kind is best-effort metadata: a failed parent stat omits
		// the field rather than failing an already-authorized grant.
		if stat, err := statter.Stat(uri); err == nil && stat.Exists {
			grant.MediaKind = stat.ContentType
		}
	}
	return grant, nil
}

// isReviewer allows only privileged roles to read evidence media.
func isReviewer(identity domain.CallerIdentity) bool {
	return identity.HasRole("admin") || identity.HasRole("moderator")
}
