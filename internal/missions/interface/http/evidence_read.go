package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// mediaURLRequest carries the media reference the caller wants to read and
// the optional variant selector: absent/"original" reads the object itself,
// "thumbnail" reads the derived preview key. Variant stays raw so an
// explicit null, empty, or non-string value is distinguishable from an
// absent field — only absence defaults to the original.
type mediaURLRequest struct {
	MediaURI string          `json:"media_uri"`
	Variant  json.RawMessage `json:"variant"`
}

// mediaURLResponse is the read-grant payload; media_kind is emitted only
// for the thumbnail variant when the parent's content type is known.
type mediaURLResponse struct {
	DownloadURL string `json:"download_url"`
	MediaKind   string `json:"media_kind,omitempty"`
}

// RequestEvidenceReadHandler returns an HTTP handler for issuing evidence
// read grants: reviewers may read any contract media; an active roster
// member may read back any media attached to the contract's evidence.
func RequestEvidenceReadHandler(app *application.RequestEvidenceReadHandler) nethttp.Handler {
	mux := nethttp.NewServeMux()
	mux.HandleFunc("POST /api/v1/missions/contracts/{contract_id}/evidence/media-url", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		contractID := r.PathValue("contract_id")

		var req mediaURLRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(nethttp.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST"})
			return
		}

		variant, ok := decodeVariant(req.Variant)
		if !ok {
			w.WriteHeader(nethttp.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST"})
			return
		}

		identity, err := CallerIdentityFromContext(r.Context())
		if err != nil {
			w.WriteHeader(nethttp.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "UNAUTHORIZED"})
			return
		}

		grant, err := app.HandleWithVariant(identity, contractID, req.MediaURI, variant)
		if err != nil {
			status := nethttp.StatusUnprocessableEntity
			if errors.Is(err, domain.ErrCallerNotAuthorized) {
				status = nethttp.StatusForbidden
			}
			if errors.Is(err, domain.ErrInvalidEvidenceVariant) {
				status = nethttp.StatusBadRequest
			}
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": PublicCode(err)})
			return
		}

		w.WriteHeader(nethttp.StatusOK)
		_ = json.NewEncoder(w).Encode(mediaURLResponse{
			DownloadURL: grant.URL,
			MediaKind:   grant.MediaKind,
		})
	})
	return mux
}

// decodeVariant resolves the raw variant field: absent defaults to the
// original media; an explicit null, empty string, or non-string value is
// rejected as malformed input.
func decodeVariant(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", true
	}
	var variant string
	if err := json.Unmarshal(raw, &variant); err != nil || variant == "" {
		return "", false
	}
	return variant, true
}
