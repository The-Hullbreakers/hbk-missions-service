package http

// memberContractDetail minimizes the member projection: staged credits and
// rejected units are scoped to the caller. The caller's own credits keep
// their evidence media reference so the member can reopen it through the
// read-grant flow; credits staged under other recipients never reach this
// projection, so teammates' media stays hidden.
func memberContractDetail(detail contractDetail, playerID string) contractDetail {
	credits := make([]detailCredit, 0, len(detail.PendingCredits))
	for _, credit := range detail.PendingCredits {
		if credit.RecipientID != playerID {
			continue
		}
		credits = append(credits, credit)
	}
	detail.PendingCredits = credits
	rejected := make([]detailUnitRef, 0, len(detail.RejectedUnits))
	for _, unit := range detail.RejectedUnits {
		if unit.RecipientID == playerID {
			rejected = append(rejected, unit)
		}
	}
	detail.RejectedUnits = rejected
	return detail
}
