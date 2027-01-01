package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// homeWithALinkedCache is a home folder with two caches, one of them a link to
// a folder beside it, as an agent may have left.
func homeWithALinkedCache(t *testing.T) (linked string, cache string, outside string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	linked, cache, outside = filepath.Join(root, "home", ".npm"), filepath.Join(root, "home", ".yarn"), filepath.Join(root, "outside")
	for _, folder := range []string{cache, outside} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, linked); err != nil {
		t.Skip("no links here:", err)
	}
	return linked, cache, outside
}

// An agent may replace a cache by a link where it can write: its next start
// must not open what the link leads to.
func TestAFolderThatIsALinkIsNotHandedToTheSandbox(t *testing.T) {
	linked, cache, outside := homeWithALinkedCache(t)
	for name, sandbox := range map[string]agents.Sandbox{
		"a cache":        {CacheFolders: []string{linked, cache}},
		"the git folder": {WritableFolders: []string{linked}, CacheFolders: []string{cache}},
	} {
		t.Run(name, func(t *testing.T) {
			settings := launchedSettings(t, agents.LaunchRequest{Sandbox: &sandbox})
			var launched launchedSandbox
			if err := json.Unmarshal(settings["sandbox"], &launched); err != nil {
				t.Fatal(err)
			}
			if got := launched.Filesystem.AllowWrite; !slices.Equal(got, []string{cache}) {
				t.Errorf("allowWrite = %q, want only %s: the link leads to %s", got, cache, outside)
			}
		})
	}
}

// A user who moved a cache to another disk has to learn why it is read only.
func TestTheAgentLearnsWhichFoldersAreLinks(t *testing.T) {
	linked, cache, _ := homeWithALinkedCache(t)
	for system, wayOut := range map[string]string{"darwin": allowingLinkedFolder, "linux": allowingLinkedFolder, "windows": replacingLinkedFolder} {
		told := func(caches ...string) string {
			provider := New()
			provider.system = system
			launch, err := provider.Launch(agents.LaunchRequest{WorkingDirectory: t.TempDir(), Sandbox: &agents.Sandbox{CacheFolders: caches}})
			if err != nil {
				t.Fatal(err)
			}
			index := slices.Index(launch.Arguments, "--append-system-prompt")
			if index < 0 {
				return ""
			}
			return launch.Arguments[index+1]
		}
		if got := told(linked, cache); !strings.Contains(got, "`"+linked+"`") || strings.Contains(got, "`"+cache+"`") || !strings.Contains(got, wayOut) {
			t.Errorf("%s: instructions = %q, want the link named alone, with the way out", system, got)
		}
		if got := told(cache); strings.Contains(got, "link") {
			t.Errorf("%s: instructions = %q, want nothing about links", system, got)
		}
	}
}
