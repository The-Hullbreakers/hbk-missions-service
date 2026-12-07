package application

import "github.com/hbk/hbk-missions-service/internal/missions/domain"

// UploadGrant is a short-lived, policy-constrained grant to upload one
// evidence object. URL is the presigned endpoint; MediaURI is the
// server-generated reference the client echoes back at confirmation.
type UploadGrant struct {
	URL      string
	MediaURI domain.MediaURI
}

// ReadGrant is a short-lived grant to retrieve one evidence object.
// MediaKind optionally carries the parent object's content type — set only
// when the grant serves a derived variant such as the thumbnail.
type ReadGrant struct {
	URL       string
	MediaKind string
}

// ObjectStat describes a stored evidence object; a phantom key resolves
// Exists=false rather than an error.
type ObjectStat struct {
	Exists      bool
	ContentType string
}

// EvidenceUploadPresigner issues upload grants for evidence objects.
type EvidenceUploadPresigner interface {
	PresignUpload(key, contentType string, maxBytes int64) (UploadGrant, error)
}

// EvidenceWriteOncePresigner issues upload grants whose PUT the store
// enforces as write-once (S3 If-None-Match): a grant outliving the
// application existence check still cannot overwrite a stored object.
// Callers must send the signed conditional header with the PUT.
type EvidenceWriteOncePresigner interface {
	PresignUploadOnce(key, contentType string, maxBytes int64) (UploadGrant, error)
}

// EvidenceObjectExistence reports whether an evidence object is stored —
// the minimal port a use case needs when existence alone gates a decision.
type EvidenceObjectExistence interface {
	Exists(uri domain.MediaURI) (bool, error)
}

// EvidenceObjectReader verifies stored evidence and issues read grants.
type EvidenceObjectReader interface {
	EvidenceObjectExistence
	PresignRead(uri domain.MediaURI) (ReadGrant, error)
}

// EvidenceObjectStatter reads stored-object metadata — used for the parent
// object's content type when a derived-variant read grant is issued.
type EvidenceObjectStatter interface {
	Stat(uri domain.MediaURI) (ObjectStat, error)
}

// EvidenceObjectRemover deletes a stored evidence object.
type EvidenceObjectRemover interface {
	Delete(uri domain.MediaURI) error
}

// EvidenceObjectStore verifies and deletes stored evidence objects — the
// port the removal use case consumes: staged media is flagged then deleted,
// while an uploaded object no pending credit references is deleted outright.
type EvidenceObjectStore interface {
	EvidenceObjectExistence
	Delete(uri domain.MediaURI) error
}

// EvidenceRemovalWriter persists flag-only evidence retraction: a focused
// conditional update of the pending-credit attributes that cannot alter
// merit, standing, or lifecycle state — so it stays available after season
// finalization.
type EvidenceRemovalWriter interface {
	SaveEvidenceRemoval(contract *domain.MissionContract) error
}

// EvidenceRetractionMarker records per-object retraction tombstones that
// coordinate unstaged blob deletion with credit staging writes.
type EvidenceRetractionMarker interface {
	MarkRetracted(uri domain.MediaURI) error
	WithdrawRetracted(uri domain.MediaURI) error
}

// EvidenceBlobStore is the combined storage port the composition injects
// into the evidence use cases.
type EvidenceBlobStore interface {
	EvidenceUploadPresigner
	EvidenceWriteOncePresigner
	EvidenceObjectReader
	EvidenceObjectStatter
	EvidenceObjectRemover
}
