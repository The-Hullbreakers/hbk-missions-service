package composition_test

import (
	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// blobStoreFake simulates a blob backend: issued upload grants mark the key
// as stored (as a successful client upload would), Exists sees stored keys,
// Delete drops them.
type blobStoreFake struct {
	stored map[string]bool
}

func (f *blobStoreFake) PresignUpload(key, _ string, _ int64) (application.UploadGrant, error) {
	f.stored[key] = true
	return application.UploadGrant{URL: "https://signed.example/upload?key=" + key, MediaURI: domain.MediaURI(key)}, nil
}

func (f *blobStoreFake) Exists(uri domain.MediaURI) (bool, error) {
	return f.stored[string(uri)], nil
}

func (f *blobStoreFake) PresignRead(uri domain.MediaURI) (application.ReadGrant, error) {
	return application.ReadGrant{URL: "https://signed.example/read?key=" + string(uri)}, nil
}

func (f *blobStoreFake) Delete(uri domain.MediaURI) error {
	delete(f.stored, string(uri))
	return nil
}
