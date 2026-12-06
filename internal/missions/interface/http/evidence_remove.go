package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// RemoveEvidenceHandler returns an HTTP handler for retracting staged
// evidence media: authorized callers flag the pending credit's media
// reference removed and the stored object is deleted.
func RemoveEvidenceHandler(app *application.RemoveEvidenceHandler) nethttp.Handler {
	mux := nethttp.NewServeMux()
	mux.HandleFunc("DELETE /api/v1/missions/contracts/{contract_id}/evidence/{object_id}", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		contractID := r.PathValue("contract_id")
		objectID := r.PathValue("object_id")

		identity, err := CallerIdentityFromContext(r.Context())
		if err != nil {
			w.WriteHeader(nethttp.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "UNAUTHORIZED"})
			return
		}

		if err := app.Handle(identity, contractID, objectID); err != nil {
			status := nethttp.StatusUnprocessableEntity
			if errors.Is(err, domain.ErrCallerNotAuthorized) {
				status = nethttp.StatusForbidden
			}
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": PublicCode(err)})
			return
		}

		w.WriteHeader(nethttp.StatusNoContent)
	})
	return mux
}
