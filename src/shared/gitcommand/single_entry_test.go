package gitcommand

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// gitStart matches code that starts git itself, which would go around the
// protection of the reads.
var gitStart = regexp.MustCompile(`exec\.Command(Context)?\([^)]*"git"`)

func TestOnlyThisPackageStartsGit(t *testing.T) {
	sources := filepath.Join("..", "..")
	err := filepath.WalkDir(sources, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		if folder := filepath.Base(filepath.Dir(path)); folder == "gitcommand" || folder == "gittest" {
			return nil
		}
		content, err := os.ReadFile(path)
		if err == nil && gitStart.Match(content) {
			t.Errorf("%s starts git without gitcommand", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
