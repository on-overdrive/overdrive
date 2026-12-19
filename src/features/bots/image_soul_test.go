package bots

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pngHeader is enough of a PNG for its content to be recognised.
var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")

func TestAnImageReplacesTheFaceAndTheFaceComesBack(t *testing.T) {
	service, _, _, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code", Avatar: Avatar{Shape: "drop", Color: "teal"}})
	directory := t.TempDir()
	picked := filepath.Join(directory, "face.bin")
	os.WriteFile(picked, pngHeader, 0o600)

	withImage, err := service.SetImage(bot.ID, picked)
	if err != nil || !withImage.HasImage || withImage.Avatar.Shape != "drop" {
		t.Fatalf("SetImage() = %+v, %v", withImage, err)
	}
	if image, err := service.Image(bot.ID); err != nil || !strings.HasPrefix(image, "data:image/png;base64,") {
		t.Fatalf("Image() = %q, %v", image, err)
	}
	if listed, _ := service.List(); !listed[0].HasImage {
		t.Fatal("the list does not tell of the image")
	}
	// Another image replaces the first, whatever its format.
	gif := filepath.Join(directory, "other")
	os.WriteFile(gif, []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), 0o600)
	if _, err := service.SetImage(bot.ID, gif); err != nil {
		t.Fatal(err)
	}
	if matches, _ := filepath.Glob(filepath.Join(bot.Folder, imageBaseName+".*")); len(matches) != 1 {
		t.Fatalf("image files = %v", matches)
	}

	removed, err := service.RemoveImage(bot.ID)
	if err != nil || removed.HasImage || removed.Avatar.Color != "teal" {
		t.Fatalf("RemoveImage() = %+v, %v", removed, err)
	}
	if image, _ := service.Image(bot.ID); image != "" {
		t.Fatalf("Image() = %q after the removal", image)
	}
}

func TestAnImageThatIsNotAllowedIsRefused(t *testing.T) {
	service, _, _, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	directory := t.TempDir()
	text := filepath.Join(directory, "face.png")
	os.WriteFile(text, []byte("not an image, whatever its name says"), 0o600)
	large := filepath.Join(directory, "large.png")
	os.WriteFile(large, append(pngHeader, make([]byte, maximumImageSize)...), 0o600)

	for name, path := range map[string]string{"text": text, "large": large, "missing": filepath.Join(directory, "none.png"), "folder": directory} {
		if _, err := service.SetImage(bot.ID, path); err == nil {
			t.Fatalf("%s: the image was accepted", name)
		}
	}
	if current, _ := service.store.read(bot.ID); current.HasImage {
		t.Fatal("a refused image was kept")
	}
}

func TestTheSoulEditedByTheUserKeepsTheTemperamentWhileItsMarksStay(t *testing.T) {
	service, _, _, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code", Avatar: Avatar{Temperament: "grumpy"}})
	source, _ := service.SoulSource(bot.ID)
	if !strings.Contains(source, temperamentMarkStart) {
		t.Fatalf("source = %q", source)
	}

	if err := service.SetSoul(bot.ID, "I watch the servers.\n\n"+source); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Update(bot.ID, Draft{Name: "Atlas", ProviderIdentifier: "claude-code", Avatar: Avatar{Temperament: "shy"}}); err != nil {
		t.Fatal(err)
	}
	soul, _ := service.SoulSource(bot.ID)
	if !strings.HasPrefix(soul, "I watch the servers.") || !strings.Contains(soul, "You are shy.") || strings.Contains(soul, "You are grumpy.") {
		t.Fatalf("soul = %q", soul)
	}

	// Without the marks, the file is the user's alone.
	own := "Only my words."
	if err := service.SetSoul(bot.ID, own); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Update(bot.ID, Draft{Name: "Atlas", ProviderIdentifier: "claude-code", Avatar: Avatar{Temperament: "zany"}}); err != nil {
		t.Fatal(err)
	}
	if soul, _ := service.SoulSource(bot.ID); soul != own {
		t.Fatalf("soul = %q, want it untouched", soul)
	}
	if shown, _ := service.Soul(bot.ID); shown != own {
		t.Fatalf("Soul() = %q", shown)
	}
	if err := service.SetSoul("missing", "x"); err == nil {
		t.Fatal("the soul of a bot that does not exist was written")
	}
}
