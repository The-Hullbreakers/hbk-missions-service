package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

type rankedMessageResponse struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	SeasonID     string `json:"season_id,omitempty"`
	Rank         *int   `json:"rank,omitempty"`
	Merits       *int   `json:"merits,omitempty"`
	Participants *int   `json:"participants,omitempty"`
}

type rankedMessagesResponse struct {
	Messages []rankedMessageResponse `json:"messages"`
}

func writeRankedMessageError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
}

// RankedMessagesHandler serves the authenticated caller's pending ranked
// messages. The response is per-player and must never be shared-cached.
func RankedMessagesHandler(app *application.GetRankedMessagesHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, err := CallerIdentityFromContext(r.Context())
		if err != nil {
			writeRankedMessageError(w, http.StatusUnauthorized, "UNAUTHORIZED")
			return
		}
		messages, err := app.Handle(r.Context(), identity)
		if err != nil {
			writeRankedMessageError(w, http.StatusInternalServerError, "INTERNAL_ERROR")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "private, no-store")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(rankedMessagesResponse{Messages: toRankedMessageResponses(messages)})
	}
}

// AcknowledgeRankedMessageHandler records the caller's acknowledgement for
// an eligible message ID. Ineligible IDs return 404; success is a bare 204.
func AcknowledgeRankedMessageHandler(app *application.AcknowledgeRankedMessageHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, err := CallerIdentityFromContext(r.Context())
		if err != nil {
			writeRankedMessageError(w, http.StatusUnauthorized, "UNAUTHORIZED")
			return
		}
		if err := app.Handle(r.Context(), identity, r.PathValue("message_id")); err != nil {
			status := http.StatusInternalServerError
			code := "INTERNAL_ERROR"
			if errors.Is(err, domain.ErrRankedMessageNotFound) {
				status = http.StatusNotFound
				code = PublicCode(err)
			}
			writeRankedMessageError(w, status, code)
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		w.WriteHeader(http.StatusNoContent)
	}
}

func toRankedMessageResponses(messages []application.RankedMessage) []rankedMessageResponse {
	responses := make([]rankedMessageResponse, 0, len(messages))
	for _, message := range messages {
		response := rankedMessageResponse{ID: message.ID, Kind: message.Kind, SeasonID: message.SeasonID}
		if message.Placement != nil {
			rank, merits, participants := message.Placement.Rank, message.Placement.Merits, message.Placement.Participants
			response.Rank = &rank
			response.Merits = &merits
			response.Participants = &participants
		}
		responses = append(responses, response)
	}
	return responses
}
