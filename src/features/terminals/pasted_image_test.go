package terminals

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

func TestAPastedImageIsSavedToATemporaryFile(t *testing.T) {
	t.Setenv("TMP", t.TempDir())
	t.Setenv("TMPDIR", os.Getenv("TMP"))
	service := NewService(nil)
	content := []byte("\x89PNG pixels")

	path, err := service.SavePastedImage(PastedImage{Data: base64.StdEncoding.EncodeToString(content), MediaType: "image/png"})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(path) != ".png" {
		t.Fatalf("path = %s", path)
	}
	if saved, err := os.ReadFile(path); err != nil || string(saved) != string(content) {
		t.Fatalf("saved = %q, %v", saved, err)
	}
	if _, err := service.SavePastedImage(PastedImage{Data: "aGk=", MediaType: "text/html"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("a document was saved: %v", err)
	}
}

func TestAPastedImageIsReadBackByItsName(t *testing.T) {
	t.Setenv("TMP", t.TempDir())
	t.Setenv("TMPDIR", os.Getenv("TMP"))
	service := NewService(nil)
	path, err := service.SavePastedImage(PastedImage{Data: base64.StdEncoding.EncodeToString([]byte("jpeg")), MediaType: "image/jpeg"})
	if err != nil {
		t.Fatal(err)
	}

	image, err := service.ReadPastedImage(filepath.Base(path))
	if err != nil {
		t.Fatal(err)
	}
	if image != "data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString([]byte("jpeg")) {
		t.Fatalf("image = %s", image)
	}
	if _, err := service.ReadPastedImage(strings.Replace(filepath.Base(path), "image-", "image-0", 1)); err == nil {
		t.Fatal("read an image with a name SavePastedImage never gives")
	}
	if _, err := service.ReadPastedImage("image-0123456789abcdef.png"); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("a missing image = %v", err)
	}
}

func TestReadPastedImageRefusesOtherFiles(t *testing.T) {
	service := NewService(nil)
	for _, name := range []string{"../secret.png", "image-0123456789abcdef.txt", "notes.png", `..\image-0123456789abcdef.png`} {
		if _, err := service.ReadPastedImage(name); !failures.Is(err, failures.KindInvalidInput) {
			t.Fatalf("ReadPastedImage(%q) = %v", name, err)
		}
	}
}
