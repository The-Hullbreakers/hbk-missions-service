package domain

// completionCredit builds the deterministic COMPLETION credit. The
// confirmation id is derived from the contract so a retried write under
// attribute_not_exists is a no-op rather than a second credit.
func (c *MissionContract) completionCredit() (MeritCredit, error) {
	roster := c.Roster()
	recipient := c.recipient(roster)
	confirmationID, err := NewConfirmationID(c.ContractID, CompletionObjectiveID, c.ContractID, recipient)
	if err != nil {
		return MeritCredit{}, err
	}
	return MeritCredit{
		SeasonID:       c.SeasonID,
		Category:       c.Offer.Category,
		Track:          c.track(),
		RecipientID:    recipient,
		Amount:         c.Offer.CompletionReward,
		ContractID:     c.ContractID,
		ObjectiveID:    CompletionObjectiveID,
		UnitID:         c.ContractID,
		ConfirmationID: confirmationID.String(),
	}, nil
}

// CompletionObjectiveID is the reserved objective identifier for the credit a
// contract emits when it reaches COMPLETED.
const CompletionObjectiveID = "COMPLETION"
