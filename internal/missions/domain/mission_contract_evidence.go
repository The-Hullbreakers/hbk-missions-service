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
	return nil
}

// EvidenceRemoved reports whether a pending credit records uri as removed —
// removed media grants no read and does not satisfy the review bar.
func (c *MissionContract) EvidenceRemoved(uri MediaURI) bool {
	if c == nil {
		return false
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
