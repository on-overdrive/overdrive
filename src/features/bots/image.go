package bots

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// maximumImageSize bounds the image of a bot.
const maximumImageSize = 2 * 1024 * 1024

// imageBaseName names the image in the folder of a bot, before its extension.
const imageBaseName = "image"

// imageTypes are the formats of an image, by what their content says, with
// the extension the file keeps.
var imageTypes = map[string]string{
	"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/gif": ".gif",
}

// imageFile returns the image of a folder, empty when there is none.
func imageFile(folder string) string {
	for _, extension := range imageTypes {
		path := filepath.Join(folder, imageBaseName+extension)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// SetImage gives a bot the image of a file the user picked, drawn in place of
// its face. The face stays saved, and comes back with RemoveImage.
func (service *Service) SetImage(botID string, path string) (Bot, error) {
	information, err := os.Stat(path)
	if err != nil || information.IsDir() {
		return Bot{}, failures.New(failures.KindInvalidInput, "this file cannot be read")
	}
	if information.Size() > maximumImageSize {
		return Bot{}, failures.New(failures.KindInvalidInput, "the image is larger than 2 MB")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return Bot{}, failures.New(failures.KindInvalidInput, "this file cannot be read")
	}
	extension, allowed := imageTypes[http.DetectContentType(content)]
	if !allowed {
		return Bot{}, failures.New(failures.KindInvalidInput, "choose a PNG, JPEG, WebP or GIF image")
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bot, err := service.store.read(botID)
	if err != nil {
		return Bot{}, failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	if err := removeImages(bot.Folder); err != nil {
		return Bot{}, err
	}
	if err := writeFile(filepath.Join(bot.Folder, imageBaseName+extension), string(content)); err != nil {
		return Bot{}, err
	}
	return service.attach(withImage(bot, true))
}

// RemoveImage takes the image of a bot away: its face is drawn again.
func (service *Service) RemoveImage(botID string) (Bot, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bot, err := service.store.read(botID)
	if err != nil {
		return Bot{}, failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	if err := removeImages(bot.Folder); err != nil {
		return Bot{}, err
	}
	return service.attach(withImage(bot, false))
}

// Image returns the image of a bot as a data URL; empty when it has none.
func (service *Service) Image(botID string) (string, error) {
	service.mutex.Lock()
	bot, err := service.store.read(botID)
	service.mutex.Unlock()
	if err != nil {
		return "", failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	path := imageFile(bot.Folder)
	if path == "" {
		return "", nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading the image of the bot: %w", err)
	}
	return "data:" + http.DetectContentType(content) + ";base64," + base64.StdEncoding.EncodeToString(content), nil
}

func withImage(bot Bot, has bool) Bot {
	bot.HasImage = has
	return bot
}

func removeImages(folder string) error {
	for _, extension := range imageTypes {
		if err := os.Remove(filepath.Join(folder, imageBaseName+extension)); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("removing the image of the bot: %w", err)
		}
	}
	return nil
}
