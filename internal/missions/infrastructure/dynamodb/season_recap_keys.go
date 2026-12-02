package dynamodb

import (
	"fmt"
	"time"
)

// Season recap storage keys. Recap placement rows are staged per player
// under the locked attempt and only become visible through the committed
// by-season ready marker; the newest-order index orders published recaps
// by adjudication cutoff.

func recapPartition(seasonID string) string { return "RECAP#" + seasonID }

func recapMarkerPartition() string { return "SEASON_RECAP" }

func recapOrderPartition() string { return "RECAP_ORDER" }

func recapPlacementSK(attemptID, playerID string) string {
	return attemptID + "#" + playerID
}

// recapOrderSortKey orders published recaps newest-first: fixed-width UTC
// nanoseconds, then season and attempt for a deterministic tie-break.
func recapOrderSortKey(cutoff time.Time, seasonID, attemptID string) string {
	return fmt.Sprintf("%019d#%s#%s", cutoff.UTC().UnixNano(), seasonID, attemptID)
}
