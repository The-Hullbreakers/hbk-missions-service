package application

import "context"

// RankedIntroID is the constant intro message shown to every authenticated
// member until acknowledged.
const RankedIntroID = "ranked-intro.v1"

const (
	seasonRecapMessagePrefix = "season-recap:"
	rankedMessageKindRecap   = "season_recap"
	rankedMessageKindIntro   = "intro"
	// maxRankedMessageIDLength bounds caller-supplied message IDs; the
	// longest legitimate ID is "season-recap:" plus a 128-char season ID.
	maxRankedMessageIDLength = 256
)

// seasonRecapMessageID builds the ranked-message ID for one published recap.
func seasonRecapMessageID(seasonID string) string { return seasonRecapMessagePrefix + seasonID }

// SeasonRecapPlacement is the caller's own published recap position.
type SeasonRecapPlacement struct {
	Rank         int
	Merits       int
	Participants int
}

// RankedMessage is one pending ranked message for the authenticated caller.
type RankedMessage struct {
	ID        string
	Kind      string
	SeasonID  string
	Placement *SeasonRecapPlacement
}

// RankedMessageReader loads the published recap state and the caller's
// acknowledgement receipts. All reads are strongly consistent point reads
// or the single newest-first recap query — never scans, never live
// standings.
type RankedMessageReader interface {
	// LatestRecapSeason returns the newest published official recap season
	// ID, or "" when none exists.
	LatestRecapSeason(ctx context.Context) (string, error)
	// PublishedRecapPlacement resolves the by-season ready marker to its
	// exact attempt and point-reads the caller's placement row. It returns
	// nil when the season has no published recap or the caller holds no
	// placement in it.
	PublishedRecapPlacement(ctx context.Context, seasonID, playerID string) (*SeasonRecapPlacement, error)
	// Acknowledged reports whether the caller already acknowledged the
	// message ID.
	Acknowledged(ctx context.Context, playerID, messageID string) (bool, error)
}

// RankedMessageWriter records the caller's acknowledgement receipt.
// ConditionalCheckFailed on the receipt write means the acknowledgement
// already exists and is treated as success by the adapter.
type RankedMessageWriter interface {
	Acknowledge(ctx context.Context, playerID, messageID string) error
}
