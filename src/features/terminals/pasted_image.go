package terminals

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// pastedImageExtensions are the image types a terminal accepts from the
// clipboard, by media type.
var pastedImageExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// PastedImage is an image of the clipboard, encoded in base64.
type PastedImage struct {
	Data      string `json:"data"`
	MediaType string `json:"mediaType"`
}

// SavePastedImage writes an image pasted in a terminal to a temporary file and
// returns its path, which the terminal types as for a dropped file: agents
// attach an image given by its path, and a terminal cannot carry the image
// itself.
func (service *Service) SavePastedImage(image PastedImage) (string, error) {
	extension, supported := pastedImageExtensions[image.MediaType]
	if !supported {
		return "", failures.New(failures.KindInvalidInput, "only PNG, JPEG, GIF and WebP images can be pasted")
	}
	content, err := base64.StdEncoding.DecodeString(image.Data)
	if err != nil || len(content) == 0 {
		return "", failures.New(failures.KindInvalidInput, "the pasted image could not be read")
	}
	directory := filepath.Join(os.TempDir(), "overdrive", "pasted-images")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	name := make([]byte, 8)
	if _, err := rand.Read(name); err != nil {
		return "", err
	}
	path := filepath.Join(directory, "image-"+hex.EncodeToString(name)+extension)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return "", err
	}
	return path, nil
}
