package claudecode

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// runInside runs a script that may write only to the folders a launch allows,
// followed through their links: the sandbox of macOS as an earlier Claude Code
// set it, without what it protects besides.
func runInside(t *testing.T, sandbox agents.Sandbox, script string) (string, error) {
	t.Helper()
	settings := launchedSettings(t, agents.LaunchRequest{Sandbox: &sandbox})
	var launched launchedSandbox
	if err := json.Unmarshal(settings["sandbox"], &launched); err != nil {
		t.Fatal(err)
	}
	profile := strings.Builder{}
	profile.WriteString("(version 1)\n(allow default)\n(deny file-write*)\n(allow file-write* (literal \"/dev/null\"))\n")
	for _, folder := range launched.Filesystem.AllowWrite {
		resolved, err := filepath.EvalSymlinks(folder)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&profile, "(allow file-write* (subpath %q))\n", resolved)
	}
	run := func(script string) (string, error) {
		output, err := exec.Command("/usr/bin/sandbox-exec", "-p", profile.String(), "/bin/sh", "-c", script).CombinedOutput()
		return string(output), err
	}
	if output, err := run(":"); err != nil {
		if os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") != "" {
			t.Fatalf("%v: %s", err, output)
		}
		t.Skip("no sandbox can start here, as in another one:", output)
	}
	return run(script)
}

// The whole way: an agent replaces a cache by a link from its sandbox, then
// starts again.
func TestACacheAnAgentReplacedByALinkOpensNothingToItsNextStart(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cache, other, outside := filepath.Join(root, "cache"), filepath.Join(root, "other"), filepath.Join(root, "outside")
	for _, folder := range []string{cache, other, outside} {
		if err := os.Mkdir(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sandbox := agents.Sandbox{CacheFolders: []string{cache, other}}
	made := filepath.Join(outside, "made")
	if output, err := runInside(t, sandbox, "echo made > '"+made+"'"); err == nil {
		t.Fatalf("the sandbox holds nothing: %s", output)
	}
	if output, err := runInside(t, sandbox, "mv '"+cache+"' '"+other+"/moved' && ln -s '"+outside+"' '"+cache+"'"); err != nil {
		t.Fatalf("an agent cannot replace its cache: %v, %s", err, output)
	}

	if output, err := runInside(t, sandbox, "echo made > '"+filepath.Join(cache, "made")+"'"); err == nil {
		t.Errorf("the next start wrote through the link: %s", output)
	}
	if _, err := os.Stat(made); err == nil {
		t.Error("it made a file where the link leads")
	}
	if output, err := runInside(t, sandbox, "echo made > '"+filepath.Join(other, "made")+"'"); err != nil {
		t.Errorf("the other cache is closed: %v, %s", err, output)
	}
}
