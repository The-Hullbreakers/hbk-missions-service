package application_test

import (
	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// fakeEvidenceStore is a hand-written double for the evidence blob ports.
// contentTypes supplies the stored object's declared media kind for Stat.
type fakeEvidenceStore struct {
	exists        map[string]bool
	contentTypes  map[string]string
	existsErr     error
	statErr       error
	uploadErr     error
	readErr       error
	deleteErr     error
	uploadKey     string
	uploadCT      string
	uploadMax     int64
	presignedOnce bool
	readURI       domain.MediaURI
	statURI       domain.MediaURI
	deletedURI    domain.MediaURI
}

func (f *fakeEvidenceStore) PresignUpload(key, contentType string, maxBytes int64) (application.UploadGrant, error) {
	f.uploadKey, f.uploadCT, f.uploadMax = key, contentType, maxBytes
	return application.UploadGrant{URL: "https://signed.example/upload", MediaURI: domain.MediaURI(key)}, f.uploadErr
}

// PresignUploadOnce records that the write-once grant path was used —
// thumbnail grants must never fall back to an unconditional PUT grant.
func (f *fakeEvidenceStore) PresignUploadOnce(key, contentType string, maxBytes int64) (application.UploadGrant, error) {
	f.presignedOnce = true
	return f.PresignUpload(key, contentType, maxBytes)
}

func (f *fakeEvidenceStore) Exists(uri domain.MediaURI) (bool, error) {
	if f.existsErr != nil {
		return false, f.existsErr
	}
	return f.exists[string(uri)], nil
}

func (f *fakeEvidenceStore) PresignRead(uri domain.MediaURI) (application.ReadGrant, error) {
	f.readURI = uri
	return application.ReadGrant{URL: "https://signed.example/read"}, f.readErr
}

func (f *fakeEvidenceStore) Delete(uri domain.MediaURI) error {
	f.deletedURI = uri
	delete(f.exists, string(uri))
	return f.deleteErr
}

// Stat reports the stored object's metadata: absent keys resolve
// Exists=false, present keys report the recorded content type.
func (f *fakeEvidenceStore) Stat(uri domain.MediaURI) (application.ObjectStat, error) {
	f.statURI = uri
	if f.statErr != nil {
		return application.ObjectStat{}, f.statErr
	}
	return application.ObjectStat{
		Exists:      f.exists[string(uri)],
		ContentType: f.contentTypes[string(uri)],
	}, nil
}

// storedEvidence returns a fake evidence store where the given contract's
// object keys are already uploaded, plus the matching media URIs.
func storedEvidence(contractID string, objects ...string) (*fakeEvidenceStore, []string) {
	store := &fakeEvidenceStore{exists: map[string]bool{}, contentTypes: map[string]string{}}
	uris := make([]string, 0, len(objects))
	for _, object := range objects {
		uri := "evidence/" + contractID + "/" + object
		store.exists[uri] = true
		uris = append(uris, uri)
	}
	return store, uris
}
