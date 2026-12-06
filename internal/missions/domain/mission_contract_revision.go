package domain

import "sort"

// Revision returns the persistence revision last loaded with this contract —
// whole-contract writes fence on it so a stale snapshot cannot overwrite
// newer committed state. New contracts start at zero.
func (c *MissionContract) Revision() uint64 { return c.revision }

// RestoreRevision rehydrates the persisted revision marker.
func (c *MissionContract) RestoreRevision(revision uint64) { c.revision = revision }

// RetractedEvidence returns the sorted media references ever retracted on
// this contract — the durable record that survives adjudication.
func (c *MissionContract) RetractedEvidence() []string {
	retracted := make([]string, 0, len(c.retracted))
	for uri := range c.retracted {
		retracted = append(retracted, uri)
	}
	sort.Strings(retracted)
	return retracted
}

// RestoreRetractedEvidence rehydrates the persisted retraction set.
func (c *MissionContract) RestoreRetractedEvidence(uris []string) {
	c.retracted = make(map[string]bool, len(uris))
	for _, uri := range uris {
		c.retracted[uri] = true
	}
}
