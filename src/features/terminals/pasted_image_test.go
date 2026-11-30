package terminals

import (
	"encoding/base64"
	"os"
	"path/filepath"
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
