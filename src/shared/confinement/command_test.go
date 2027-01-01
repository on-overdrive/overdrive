package confinement

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func resolvedFolder(t *testing.T) string {
	t.Helper()
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func makeFolders(t *testing.T, folders ...string) {
	t.Helper()
	for _, folder := range folders {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheClosestRuleComesLast(t *testing.T) {
	root := resolvedFolder(t)
	work, temporary, settings := filepath.Join(root, "work"), filepath.Join(root, "temporary"), filepath.Join(root, "work", "settings")
	hooks, secrets := filepath.Join(settings, "hooks"), filepath.Join(work, "secrets")
	makeFolders(t, work, temporary, hooks, secrets)

	rules, err := Command{
		Confinement: Confinement{
			WritableFolders: []string{work}, TemporaryFolder: temporary,
			CacheFolders: []string{filepath.Join(root, "missing")}, ProtectedPaths: []string{hooks, filepath.Join(settings, "file")},
		},
		HiddenPaths: []string{secrets, filepath.Join(root, "none")},
	}.rules()
	if err != nil {
		t.Fatal(err)
	}
	place := func(path string, allowed access) int { return slices.Index(rules, rule{path, allowed}) }
	for _, expected := range []rule{
		{work, writable}, {temporary, writable}, {settings, pinned}, {hooks, readOnly}, {filepath.Join(settings, "file"), readOnly}, {secrets, hidden},
	} {
		if place(expected.path, expected.access) < 0 {
			t.Errorf("no rule %+v in %+v", expected, rules)
		}
	}
	if place(work, writable) > place(settings, pinned) || place(settings, pinned) > place(hooks, readOnly) {
		t.Errorf("a folder comes after what it holds: %+v", rules)
	}
	for _, each := range rules {
		if filepath.Base(each.path) == "missing" || filepath.Base(each.path) == "none" {
			t.Errorf("a path that does not exist is in the rules: %+v", each)
		}
	}
}

// Writable again, a folder in a protected one would open it.
func TestNothingInAProtectedFolderIsWritableAgain(t *testing.T) {
	root := resolvedFolder(t)
	temporary, closed := filepath.Join(root, "temporary"), filepath.Join(root, "work", "closed")
	makeFolders(t, temporary, filepath.Join(closed, "inner"))

	rules, err := Command{Confinement: Confinement{
		WritableFolders: []string{filepath.Join(root, "work")}, TemporaryFolder: temporary,
		ProtectedPaths: []string{closed, filepath.Join(closed, "inner", "file")},
	}}.rules()
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(rules, rule{filepath.Join(closed, "inner"), pinned}) {
		t.Errorf("the inside of a protected folder is open: %+v", rules)
	}
}

func TestAProtectedLinkIsProtectedWithWhatItNames(t *testing.T) {
	root := resolvedFolder(t)
	work, temporary := filepath.Join(root, "work"), filepath.Join(root, "temporary")
	target, link := filepath.Join(work, "target"), filepath.Join(work, "link")
	makeFolders(t, target, temporary)
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no links here:", err)
	}
	rules, err := Command{Confinement: Confinement{
		WritableFolders: []string{work}, TemporaryFolder: temporary, ProtectedPaths: []string{link},
	}}.rules()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(rules, rule{link, readOnly}) || !slices.Contains(rules, rule{target, readOnly}) {
		t.Errorf("rules: %+v", rules)
	}
}

func TestACommandWithoutItsFoldersIsNotConfined(t *testing.T) {
	existing := t.TempDir()
	for _, confined := range []Command{
		{},
		{Confinement: Confinement{WritableFolders: []string{existing}}},
		{Confinement: Confinement{WritableFolders: []string{filepath.Join(existing, "missing")}, TemporaryFolder: existing}},
	} {
		if _, err := confined.rules(); err == nil {
			t.Errorf("rules() of %+v succeeded", confined)
		}
	}
}
