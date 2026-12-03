package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

type recipientStandingResponse struct {
	SeasonID   string                      `json:"season_id"`
	Recipient  string                      `json:"recipient_id"`
	Track      domain.Track                `json:"track"`
	Overall    leaderboardEntryResponse    `json:"overall"`
	Categories []recipientCategoryResponse `json:"categories"`
}

type recipientCategoryResponse struct {
	Category string `json:"category"`
	leaderboardEntryResponse
}

// RecipientStandingHandler serves GET
// /api/v1/missions/seasons/{season_id}/standings/recipients/{recipient_id} —
// the named recipient's public standing; absence returns 404.
func RecipientStandingHandler(app *application.GetRecipientStandingHandler) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if _, err := CallerIdentityFromContext(r.Context()); err != nil {
			w.WriteHeader(nethttp.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "UNAUTHORIZED"})
			return
		}

		result, err := app.Handle(r.PathValue("season_id"), r.PathValue("recipient_id"))
		if err != nil {
			status := nethttp.StatusInternalServerError
			switch {
			case errors.Is(err, domain.ErrSeasonNotFound), errors.Is(err, domain.ErrStandingNotFound):
				status = nethttp.StatusNotFound
			}
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": PublicCode(err)})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(nethttp.StatusOK)
		_ = json.NewEncoder(w).Encode(recipientStandingResponse{
			SeasonID:   result.SeasonID,
			Recipient:  result.Overall.RecipientID,
			Track:      domain.TrackIndividual,
			Overall:    toEntryResponse(result.Overall),
			Categories: toCategoryResponses(result.Categories),
		})
	}
}

func toEntryResponse(entry domain.LeaderboardEntry) leaderboardEntryResponse {
	return leaderboardEntryResponse{
		Rank:              entry.Rank,
		RecipientID:       entry.RecipientID,
		Track:             string(entry.Track),
		Total:             entry.Total,
		CompletedMissions: entry.CompletedMissions,
		UniqueObjectives:  entry.UniqueObjectives,
	}
}

func toCategoryResponses(categories []application.RecipientCategoryStanding) []recipientCategoryResponse {
	out := make([]recipientCategoryResponse, len(categories))
	for i, c := range categories {
		out[i] = recipientCategoryResponse{Category: c.Category, leaderboardEntryResponse: toEntryResponse(c.Entry)}
	}
	return out
}
