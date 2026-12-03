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

// recapCutoffKey renders the adjudication cutoff exactly as stored in the
// row and marker Cutoff attributes, so readers rebuild the staged-row key
// without reparsing a timestamp.
func recapCutoffKey(cutoff time.Time) string {
	return cutoff.UTC().Format(time.RFC3339Nano)
}

// recapPlacementSK binds a staged row to the exact adjudication attempt:
// attempt identity plus cutoff. The attempt ID is deterministic per season,
// so a force-recovered lock that re-mints a new cutoff must never collide
// with rows staged under the abandoned attempt.
func recapPlacementSK(attemptID, cutoffKey, playerID string) string {
	return attemptID + "#" + cutoffKey + "#" + playerID
}

// recapOrderSortKey orders published recaps newest-first: fixed-width UTC
// nanoseconds, then season and attempt for a deterministic tie-break.
func recapOrderSortKey(cutoff time.Time, seasonID, attemptID string) string {
	return fmt.Sprintf("%019d#%s#%s", cutoff.UTC().UnixNano(), seasonID, attemptID)
}
