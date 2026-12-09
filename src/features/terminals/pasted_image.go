package terminals

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// pastedImageName matches the name SavePastedImage gives a pasted image.
var pastedImageName = regexp.MustCompile(`^image-[0-9a-f]{16}\.(png|jpg|gif|webp)$`)

// maximumShownPastedImageSize keeps huge images out of the interface.
const maximumShownPastedImageSize = 10 * 1024 * 1024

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
	directory := pastedImagesDirectory()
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

// ReadPastedImage returns an image pasted earlier, named as SavePastedImage
// named it, as a data URL, to show it in the chat.
func (service *Service) ReadPastedImage(name string) (string, error) {
	match := pastedImageName.FindStringSubmatch(name)
	if match == nil {
		return "", failures.New(failures.KindInvalidInput, name+" is not a pasted image")
	}
	content, err := os.ReadFile(filepath.Join(pastedImagesDirectory(), name))
	if errors.Is(err, fs.ErrNotExist) {
		return "", failures.New(failures.KindNotFound, "the pasted image is no longer on this computer")
	}
	if err != nil {
		return "", failures.Wrap(failures.KindNotFound, "could not read the pasted image", err)
	}
	if len(content) > maximumShownPastedImageSize {
		return "", failures.New(failures.KindInvalidInput, "the pasted image is too large to show")
	}
	mediaType := "image/" + match[1]
	if match[1] == "jpg" {
		mediaType = "image/jpeg"
	}
	return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(content), nil
}

func pastedImagesDirectory() string {
	return filepath.Join(os.TempDir(), "overdrive", "pasted-images")
}
