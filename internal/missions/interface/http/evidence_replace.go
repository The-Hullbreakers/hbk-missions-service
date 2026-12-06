package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// replaceEvidenceRequest carries the replacement media reference; the object
// key is always a contract-owned media URI already uploaded through the
// evidence upload grant.
type replaceEvidenceRequest struct {
	ObjectiveID string `json:"objective_id"`
	UnitID      string `json:"unit_id"`
	MediaURI    string `json:"media_uri"`
}

// ReplaceEvidenceHandler returns an HTTP handler for attaching fresh stored
// media to a staged credit whose evidence was retracted.
func ReplaceEvidenceHandler(app *application.ReplaceEvidenceHandler) nethttp.Handler {
	mux := nethttp.NewServeMux()
	mux.HandleFunc("POST /api/v1/missions/contracts/{contract_id}/evidence/replace", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		contractID := r.PathValue("contract_id")

		var req replaceEvidenceRequest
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

		credit, err := app.Handle(identity, contractID, req.ObjectiveID, req.UnitID, req.MediaURI)
		if err != nil {
			status := nethttp.StatusUnprocessableEntity
			if errors.Is(err, domain.ErrCallerNotAuthorized) {
				status = nethttp.StatusForbidden
			}
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": PublicCode(err)})
			return
		}

		w.WriteHeader(nethttp.StatusOK)
		_ = json.NewEncoder(w).Encode(credit)
	})
	return mux
}
