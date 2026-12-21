package claudecode

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

func confiningProvider(t *testing.T) *Provider {
	t.Helper()
	provider := New()
	provider.system = confinedSystem
	provider.UseGitCopiesFolder("/data/sandbox")
	return provider
}

func TestOverdriveConfinesClaudeCodeWhereItHasNoSandbox(t *testing.T) {
	repository, account := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(repository, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	launch, err := confiningProvider(t).Launch(agents.LaunchRequest{
		WorkingDirectory: repository,
		HookExecutable:   "/opt/overdrive",
		AccountDirectory: account,
		Sandbox:          &agents.Sandbox{WritableFolders: []string{"/work/shared/.git"}, CacheFolders: []string{"/home/user/.npm"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(strings.Join(launch.Arguments, " "), `"sandbox"`) {
		t.Errorf("arguments = %q, want no sandbox of Claude Code, which would not start", launch.Arguments)
	}
	confined := launch.Confinement
	if confined == nil {
		t.Fatal("the agent is not confined")
	}
	if want := []string{repository, account, "/work/shared/.git"}; !slices.Equal(confined.WritableFolders, want) {
		t.Errorf("writable folders = %q, want %q", confined.WritableFolders, want)
	}
	if want := []string{"/home/user/.npm"}; !slices.Equal(confined.CacheFolders, want) {
		t.Errorf("cache folders = %q, want %q", confined.CacheFolders, want)
	}
	if want := []string{filepath.Join(account, ".claude.json")}; !slices.Equal(confined.WritableFiles, want) {
		t.Errorf("writable files = %q, want %q", confined.WritableFiles, want)
	}
	for _, path := range []string{filepath.Join(account, "settings.json"), filepath.Join(repository, ".git", "hooks")} {
		if !slices.Contains(confined.ProtectedPaths, path) {
			t.Errorf("protected paths = %q, want %s", confined.ProtectedPaths, path)
		}
	}
	if confined.TemporaryFolder == "" || confined.TemporaryFolder == temporaryFolderOf(account) {
		t.Errorf("temporary folder = %q, want one for this worktree", confined.TemporaryFolder)
	}
	if launch.Environment[updaterVariable] != "1" || launch.Environment[configurationVariable] != account {
		t.Errorf("environment = %q", launch.Environment)
	}
}

func TestAResumedAgentIsConfinedToo(t *testing.T) {
	provider := confiningProvider(t)
	provider.projectsDirectory = t.TempDir()

	for name, session := range map[string]string{"the latest session": "", "a session never saved": "gone"} {
		launch, err := provider.Resume(agents.LaunchRequest{WorkingDirectory: t.TempDir(), Sandbox: &agents.Sandbox{}}, session)
		if err != nil {
			t.Fatal(err)
		}
		if launch.Confinement == nil {
			t.Errorf("%s resumes without its sandbox", name)
		}
	}
}

func TestOverdriveConfinesOnlyWhenNeeded(t *testing.T) {
	free, _ := confiningProvider(t).Launch(agents.LaunchRequest{})
	if free.Confinement != nil {
		t.Error("an agent out of the sandbox is confined")
	}
	elsewhere := New()
	elsewhere.system = "darwin"
	own, _ := elsewhere.Launch(agents.LaunchRequest{Sandbox: &agents.Sandbox{}})
	if own.Confinement != nil || !strings.Contains(strings.Join(own.Arguments, " "), `"sandbox"`) {
		t.Error("want the sandbox of Claude Code where it has one")
	}
}
