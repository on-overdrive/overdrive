package confinement

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// replaceByLink puts a link in place of a folder, as a program left by an agent
// may where it can write.
func replaceByLink(t *testing.T, folder string, target string) {
	t.Helper()
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, folder); err != nil {
		t.Skip("no links here:", err)
	}
}

// opens tells whether the rules let a command write to a path.
func opens(rules []rule, path string) bool {
	return holds(rules, writable, path) || holds(rules, pinned, path)
}

func TestAFolderReplacedByALinkDoesNotOpenWhatItLeadsTo(t *testing.T) {
	for _, replaced := range []string{"temporary", "work"} {
		t.Run(replaced, func(t *testing.T) {
			root := resolvedFolder(t)
			work, temporary, outside := filepath.Join(root, "work"), filepath.Join(root, "temporary"), filepath.Join(root, "outside")
			makeFolders(t, work, temporary, outside)
			confined := Command{Confinement: Confinement{WritableFolders: []string{work}, TemporaryFolder: temporary}}
			if _, err := confined.rules(); err != nil {
				t.Fatal(err)
			}
			replaceByLink(t, filepath.Join(root, replaced), outside)

			rules, err := confined.rules()
			if opens(rules, outside) {
				t.Errorf("the link opened %s: %+v", outside, rules)
			}
			if err == nil {
				t.Error("the command would start without its folder")
			}
		})
	}
}

// A cache may be missing, so the command runs without one that is a link.
func TestACacheReplacedByALinkDoesNotOpenWhatItLeadsTo(t *testing.T) {
	root := resolvedFolder(t)
	work, temporary, outside := filepath.Join(root, "work"), filepath.Join(root, "temporary"), filepath.Join(root, "outside")
	linked, cache, file := filepath.Join(root, "linked"), filepath.Join(root, "cache"), filepath.Join(root, "file")
	makeFolders(t, work, temporary, outside, linked, cache)
	replaceByLink(t, linked, outside)
	replaceByLink(t, file, outside)

	rules, err := Command{Confinement: Confinement{
		WritableFolders: []string{work}, TemporaryFolder: temporary, CacheFolders: []string{linked, cache}, WritableFiles: []string{file},
	}}.rules()
	if err != nil {
		t.Fatal(err)
	}
	if opens(rules, outside) {
		t.Errorf("the link opened %s: %+v", outside, rules)
	}
	if !slices.Contains(rules, rule{cache, writable}) {
		t.Errorf("the other cache is closed: %+v", rules)
	}
}

// The links that lead to a folder are those of the system, such as /tmp on
// macOS: what it opens is where they lead.
func TestAFolderBehindALinkIsOpenWhereItIs(t *testing.T) {
	root := resolvedFolder(t)
	makeFolders(t, filepath.Join(root, "real", "work"), filepath.Join(root, "real", "temporary"))
	link := filepath.Join(root, "link")
	replaceByLink(t, link, filepath.Join(root, "real"))

	rules, err := Command{Confinement: Confinement{
		WritableFolders: []string{filepath.Join(link, "work")}, TemporaryFolder: filepath.Join(link, "temporary"),
	}}.rules()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"work", "temporary"} {
		if !slices.Contains(rules, rule{filepath.Join(root, "real", name), writable}) {
			t.Errorf("%s is closed: %+v", name, rules)
		}
	}
}
