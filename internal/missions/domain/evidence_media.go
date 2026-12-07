package domain

import "sort"

// EvidenceMedia is one attached-evidence manifest entry: the media
// reference plus the confirmation coordinates (objective, unit,
// recipient) it was staged under. The manifest is the contract's record
// of media actually attached to evidence — distinct from pending credits
// (adjudication work-in-progress), the retraction set (durable denial),
// and rejected units (verdict audit).
type EvidenceMedia struct {
	MediaURI    MediaURI
	ObjectiveID string
	UnitID      string
	RecipientID string
}

// AttachedEvidence returns the manifest entries in deterministic order
// (sorted by media reference). Terminal states keep the manifest as
// evidence history (REQ-MCF-005). Entries whose reference was retracted
// are excluded — a legacy row carrying one must never list it as attached.
func (c *MissionContract) AttachedEvidence() []EvidenceMedia {
	entries := make([]EvidenceMedia, 0, len(c.evidenceMedia))
	for _, entry := range c.evidenceMedia {
		if c.EvidenceRemoved(entry.MediaURI) {
			continue
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].MediaURI < entries[j].MediaURI
	})
	return entries
}

// RestoreEvidenceMedia rehydrates persisted manifest entries, unioned
// into the set derived from staged credits so legacy rows stay coherent.
// Derived .thumb references are skipped — reserved keys never count as
// attached evidence even when a legacy or corrupted row carries one.
func (c *MissionContract) RestoreEvidenceMedia(entries []EvidenceMedia) {
	if c.evidenceMedia == nil {
		c.evidenceMedia = map[string]EvidenceMedia{}
	}
	for _, entry := range entries {
		if entry.MediaURI.IsThumbnail() {
			continue
		}
		c.evidenceMedia[string(entry.MediaURI)] = entry
	}
}

// deriveEvidenceMedia reconstructs the manifest from staged credits
// carrying live media so rows written before the manifest attribute
// existed stay coherent; RestoreEvidenceMedia unions persisted entries on
// top. Candidates are sorted by confirmation id so the picked coordinates
// are deterministic regardless of the incoming slice order.
func (c *MissionContract) deriveEvidenceMedia(pending []MeritCredit) {
	ordered := make([]MeritCredit, len(pending))
	copy(ordered, pending)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].ConfirmationID < ordered[j].ConfirmationID
	})
	for _, credit := range ordered {
		c.attachEvidence(credit)
	}
}

// attachEvidence records a manifest entry for a staged credit carrying
// media — deduped by reference, first staging wins. Derived .thumb
// references never enter the manifest: they are reserved keys, not
// attachable evidence.
func (c *MissionContract) attachEvidence(credit MeritCredit) {
	if credit.MediaURI == "" || credit.Removed || credit.MediaURI.IsThumbnail() {
		return
	}
	if c.evidenceMedia == nil {
		c.evidenceMedia = map[string]EvidenceMedia{}
	}
	key := string(credit.MediaURI)
	if _, attached := c.evidenceMedia[key]; attached {
		return
	}
	c.evidenceMedia[key] = EvidenceMedia{
		MediaURI:    credit.MediaURI,
		ObjectiveID: credit.ObjectiveID,
		UnitID:      credit.UnitID,
		RecipientID: credit.RecipientID,
	}
}

// detachEvidence drops a media reference from the manifest — retracted
// or verdict-rejected media stops counting as attached.
func (c *MissionContract) detachEvidence(uri MediaURI) {
	delete(c.evidenceMedia, string(uri))
}

// detachEvidenceIfUnreferenced resolves a rejected unit's media reference:
// when a surviving live pending credit still carries it — confirm() does
// not dedupe media — the entry is re-pointed to that carrier's coordinates
// so a rejected unit's identity never stays listed; when nothing carries
// it the entry is dropped. Removed credits never count as carriers —
// retracted media stays detached.
func (c *MissionContract) detachEvidenceIfUnreferenced(uri MediaURI) {
	var carrier MeritCredit
	attached := false
	for _, credit := range c.pendingCredits {
		if credit.MediaURI != uri || credit.Removed {
			continue
		}
		if !attached || credit.ConfirmationID < carrier.ConfirmationID {
			carrier = credit
			attached = true
		}
	}
	if !attached {
		c.detachEvidence(uri)
		return
	}
	c.evidenceMedia[string(uri)] = EvidenceMedia{
		MediaURI:    uri,
		ObjectiveID: carrier.ObjectiveID,
		UnitID:      carrier.UnitID,
		RecipientID: carrier.RecipientID,
	}
}

// CanReadContractEvidence reports whether an active roster member may
// read the attached evidence media referenced by uri: the caller must be
// on the roster and not departed, and the reference must be attached
// evidence that was never retracted. The manifest is evidence history —
// it is readable in every contract state, terminal included. Privileged
// reviewer access is evaluated by the application layer on top of this
// rule.
func (c *MissionContract) CanReadContractEvidence(identity CallerIdentity, uri MediaURI) bool {
	if c == nil || !c.IncludesPlayer(identity.PlayerID()) || c.IsDeparted(identity.PlayerID()) {
		return false
	}
	if _, attached := c.evidenceMedia[string(uri)]; !attached {
		return false
	}
	return !c.EvidenceRemoved(uri)
}
