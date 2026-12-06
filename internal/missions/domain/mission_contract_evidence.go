package domain

// CanSubmitEvidence reports whether the caller may submit evidence for this
// contract: the caller must be a roster member. Privileged roles are evaluated
// by the application layer on top of this rule.
func (c *MissionContract) CanSubmitEvidence(identity CallerIdentity) bool {
	if c == nil {
		return false
	}
	return c.IncludesPlayer(identity.PlayerID()) && !c.IsDeparted(identity.PlayerID())
}

// RemoveEvidence retracts the stored media object referenced by uri while the
// contract is still in progress: every pending credit carrying that reference
// is marked Removed — MediaURI stays for audit — so the media no longer
// satisfies the submit evidence bar nor any read grant. Flagging every match
// matters because confirm() does not dedupe media references: a shared object
// must not leave an un-removed twin behind. The staged credits themselves are
// kept for adjudication. A reference no un-removed pending credit records
// resolves ErrEvidenceMediaInvalid.
func (c *MissionContract) RemoveEvidence(uri MediaURI) error {
	if c == nil {
		return ErrContractNil
	}
	if c.State != ContractInProgress {
		return ErrContractNotInProgress
	}
	flagged := false
	for key, credit := range c.pendingCredits {
		if credit.MediaURI != uri || credit.Removed {
			continue
		}
		credit.Removed = true
		c.pendingCredits[key] = credit
		flagged = true
	}
	if !flagged {
		return ErrEvidenceMediaInvalid
	}
	c.retract(uri)
	return nil
}

// ReplaceEvidence attaches a fresh validated media reference to the staged
// credit of an already-confirmed unit whose media was retracted. The
// existing credit is updated in place — no second credit is created, phase
// progression and unit limits are untouched — while the retracted reference
// stays permanently ineligible through the durable retraction set. Only a
// pending credit flagged Removed qualifies; live media, unknown units,
// terminal states, empty references, and already-retracted targets are
// rejected.
func (c *MissionContract) ReplaceEvidence(objectiveID, unitID string, media MediaURI) (MeritCredit, error) {
	if c == nil {
		return MeritCredit{}, ErrContractNil
	}
	if c.State != ContractInProgress {
		return MeritCredit{}, ErrContractNotInProgress
	}
	if media == "" || c.EvidenceRemoved(media) {
		return MeritCredit{}, ErrEvidenceMediaInvalid
	}
	roster := c.Roster()
	if len(roster) == 0 {
		return MeritCredit{}, ErrRosterEmpty
	}
	confirmationID, err := NewConfirmationID(c.ContractID, objectiveID, unitID, c.recipient(roster))
	if err != nil {
		return MeritCredit{}, err
	}
	key := confirmationID.String()
	credit, staged := c.pendingCredits[key]
	if !staged || !credit.Removed {
		return MeritCredit{}, ErrEvidenceMediaInvalid
	}
	// The outgoing reference is retracted media; preserve it in the durable
	// set so a legacy credit whose only record was the flag stays denied.
	c.retract(credit.MediaURI)
	credit.MediaURI = media
	credit.Removed = false
	c.pendingCredits[key] = credit
	return credit, nil
}

// EvidenceRemoved reports whether a media reference was ever retracted on
// this contract — the durable retraction set survives adjudication draining
// pending credits, and a pending credit flagged Removed covers rows written
// before the set existed. Removed media grants no read, cannot be re-staged,
// and never satisfies the review bar.
func (c *MissionContract) EvidenceRemoved(uri MediaURI) bool {
	if c == nil {
		return false
	}
	if c.retracted[string(uri)] {
		return true
	}
	for _, credit := range c.pendingCredits {
		if credit.MediaURI == uri && credit.Removed {
			return true
		}
	}
	return false
}

// CanReadOwnEvidence reports whether an active roster member may read back
// the evidence media referenced by uri: the reference must be recorded on a
// pending credit staged under the caller's own player recipient and must not
// be removed. Member readback is solo-only — team credits accrue under the
// team recipient and MeritCredit records no submitter, so no team member
// qualifies. Terminal contracts have no pending work: credits already
// adjudicated away never qualify. Privileged reviewer access is evaluated by
// the application layer on top of this rule.
func (c *MissionContract) CanReadOwnEvidence(identity CallerIdentity, uri MediaURI) bool {
	if c == nil || c.State.IsTerminal() || !c.CanSubmitEvidence(identity) {
		return false
	}
	for _, credit := range c.pendingCredits {
		if credit.RecipientID == identity.PlayerID() && credit.MediaURI == uri && !credit.Removed {
			return true
		}
	}
	return false
}
