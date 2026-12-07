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
// "thumbnail" reads the derived preview key.
type mediaURLRequest struct {
	MediaURI string `json:"media_uri"`
	Variant  string `json:"variant"`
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

		identity, err := CallerIdentityFromContext(r.Context())
		if err != nil {
			w.WriteHeader(nethttp.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "UNAUTHORIZED"})
			return
		}

		grant, err := app.HandleWithVariant(identity, contractID, req.MediaURI, req.Variant)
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
