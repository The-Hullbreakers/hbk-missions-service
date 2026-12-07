package composition_test

import (
	"errors"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// blobStoreFake simulates a blob backend: issued upload grants mark the key
// as stored (as a successful client upload would), Exists sees stored keys,
// Delete drops them. deleteFailures arms the next N deletes to report an
// error without removing the object — the best-effort failure the removal
// use case tolerates after the flag commits.
type blobStoreFake struct {
	stored         map[string]bool
	contentTypes   map[string]string
	deleteFailures int
}

func (f *blobStoreFake) PresignUpload(key, _ string, _ int64) (application.UploadGrant, error) {
	f.stored[key] = true
	return application.UploadGrant{URL: "https://signed.example/upload?key=" + key, MediaURI: domain.MediaURI(key)}, nil
}

func (f *blobStoreFake) PresignUploadOnce(key, contentType string, maxBytes int64) (application.UploadGrant, error) {
	return f.PresignUpload(key, contentType, maxBytes)
}

func (f *blobStoreFake) Exists(uri domain.MediaURI) (bool, error) {
	return f.stored[string(uri)], nil
}

func (f *blobStoreFake) PresignRead(uri domain.MediaURI) (application.ReadGrant, error) {
	return application.ReadGrant{URL: "https://signed.example/read?key=" + string(uri)}, nil
}

// Stat reports the stored object's metadata — issued upload grants record
// no content type, so media_kind follows the fake's contentTypes entries.
func (f *blobStoreFake) Stat(uri domain.MediaURI) (application.ObjectStat, error) {
	return application.ObjectStat{
		Exists:      f.stored[string(uri)],
		ContentType: f.contentTypes[string(uri)],
	}, nil
}

func (f *blobStoreFake) Delete(uri domain.MediaURI) error {
	if f.deleteFailures > 0 {
		f.deleteFailures--
		return errors.New("blob backend unavailable")
	}
	delete(f.stored, string(uri))
	return nil
}
