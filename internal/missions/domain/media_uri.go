package domain

import "strings"

// MediaURI is a validated reference to a stored evidence object.
// Valid form: evidence/{contract_id}/{object_id}; never client-shaped URLs.
type MediaURI string

const evidenceKeyPrefix = "evidence/"

// NewMediaURI validates raw as an evidence object reference owned by contractID.
// It rejects empty values, foreign-contract prefixes, traversal segments, and
// any reference whose object id is missing or spans additional path levels.
func NewMediaURI(raw, contractID string) (MediaURI, error) {
	objectID, ok := strings.CutPrefix(raw, mediaPrefix(contractID))
	if !ok || objectID == "" || strings.Contains(objectID, "/") || strings.Contains(objectID, "..") {
		return "", ErrEvidenceMediaInvalid
	}
	return MediaURI(raw), nil
}

// AllowedMediaType reports whether a content type may be uploaded as evidence
// media: images and videos only.
func AllowedMediaType(contentType string) bool {
	return strings.HasPrefix(contentType, "image/") || strings.HasPrefix(contentType, "video/")
}

// AllowedThumbnailType reports whether a content type may be uploaded as an
// evidence thumbnail: images only — previews are never video containers.
func AllowedThumbnailType(contentType string) bool {
	return strings.HasPrefix(contentType, "image/")
}

// thumbnailKeySuffix marks the derived thumbnail of an evidence object.
// The suffix is reserved: a reference ending in it is a derived key, never
// admissible as attachable evidence media — admitting one would let a
// caller-named reference collide with a parent's derived thumbnail key.
const thumbnailKeySuffix = ".thumb"

// IsThumbnail reports whether this reference carries the reserved
// derived-thumbnail suffix. Attach boundaries reject such references so no
// legitimate evidence URI can equal a derived thumbnail key.
func (u MediaURI) IsThumbnail() bool {
	return strings.HasSuffix(string(u), thumbnailKeySuffix)
}

// Thumbnail returns the derived thumbnail reference for this media URI — the
// same contract prefix and object id plus the thumbnail suffix. The suffix
// keeps the object id single-segment, so the derived reference still
// validates under NewMediaURI for the same contract. Upload grants, read
// grants, and removal share this one derivation rule.
func (u MediaURI) Thumbnail() MediaURI {
	return MediaURI(string(u) + thumbnailKeySuffix)
}

// MediaPrefix returns the storage prefix for this contract's evidence objects.
func (c *MissionContract) MediaPrefix() string {
	return mediaPrefix(c.ContractID)
}

func mediaPrefix(contractID string) string {
	return evidenceKeyPrefix + contractID + "/"
}
