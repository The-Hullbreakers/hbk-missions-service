package application

import (
	"sort"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// RecipientCategoryStanding is one ranked per-category entry for a recipient.
type RecipientCategoryStanding struct {
	Category string
	Entry    domain.LeaderboardEntry
}

// RecipientStandingResult is one recipient's season-wide and per-category position.
type RecipientStandingResult struct {
	SeasonID   string
	Overall    domain.LeaderboardEntry
	Categories []RecipientCategoryStanding
}

// GetRecipientStandingHandler resolves one named recipient's standing for a
// season; absence surfaces ErrStandingNotFound.
type GetRecipientStandingHandler struct {
	seasons      SeasonReader
	credits      OverallCreditsReader
	leaderboards LeaderboardReader
}

// NewGetRecipientStandingHandler creates a handler with the required readers.
func NewGetRecipientStandingHandler(seasons SeasonReader, credits OverallCreditsReader, leaderboards LeaderboardReader) *GetRecipientStandingHandler {
	return &GetRecipientStandingHandler{seasons: seasons, credits: credits, leaderboards: leaderboards}
}

// Handle returns the recipient's overall INDIVIDUAL rank plus one ranked entry
// per category bucket where the recipient holds an INDIVIDUAL standing.
func (h *GetRecipientStandingHandler) Handle(seasonID, recipientID string) (RecipientStandingResult, error) {
	if _, err := h.seasons.Get(seasonID); err != nil {
		return RecipientStandingResult{}, err
	}
	credits, completed, err := h.credits.ListOverallCredits(seasonID)
	if err != nil {
		return RecipientStandingResult{}, err
	}
	overall, categories := recipientFacts(credits, completed, seasonID, recipientID)
	if overall == nil {
		return RecipientStandingResult{}, domain.ErrStandingNotFound
	}
	result := RecipientStandingResult{SeasonID: seasonID, Overall: *overall}
	for _, category := range categories {
		entry, err := h.categoryEntry(seasonID, category, recipientID)
		if err != nil {
			return RecipientStandingResult{}, err
		}
		if entry != nil {
			result.Categories = append(result.Categories, RecipientCategoryStanding{Category: category, Entry: *entry})
		}
	}
	return result, nil
}

// categoryEntry ranks the recipient inside one category bucket with the same
// public leaderboard projection as the category leaderboard endpoint.
func (h *GetRecipientStandingHandler) categoryEntry(seasonID, category, recipientID string) (*domain.LeaderboardEntry, error) {
	standings, err := h.leaderboards.ListStandings(seasonID, category, domain.TrackIndividual, 0)
	if err != nil {
		return nil, err
	}
	board, err := domain.BuildLeaderboard(standings, len(standings), "")
	if err != nil {
		return nil, err
	}
	for i := range board.Entries {
		if board.Entries[i].RecipientID == recipientID {
			return &board.Entries[i], nil
		}
	}
	return nil, nil
}

// recipientFacts locates the recipient's overall standing and lists the
// distinct credited categories, sorted for a deterministic response.
func recipientFacts(credits []domain.MeritCredit, completed map[string]bool, seasonID, recipientID string) (*domain.LeaderboardEntry, []string) {
	standings := domain.ProjectOverallStandings(credits, completed, seasonID)
	seen := make(map[string]bool)
	var categories []string
	for _, credit := range credits {
		if credit.SeasonID == seasonID && credit.RecipientID == recipientID && credit.Track == domain.TrackIndividual && !seen[credit.Category] {
			seen[credit.Category] = true
			categories = append(categories, credit.Category)
		}
	}
	sort.Strings(categories)
	for rank, standing := range standings {
		if standing.RecipientID == recipientID {
			return &domain.LeaderboardEntry{
				Rank:              rank + 1,
				RecipientID:       standing.RecipientID,
				Track:             standing.Track,
				Total:             standing.Total,
				CompletedMissions: standing.CompletedMissions,
				UniqueObjectives:  standing.UniqueObjectives,
			}, categories
		}
	}
	return nil, categories
}
