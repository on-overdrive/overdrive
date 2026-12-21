package agents

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// linkWorktree lays out a linked worktree as git does: its .git file names
// its folder in the repository, which names it back.
func linkWorktree(t *testing.T, repository string, name string, worktree string, gitFile string) {
	t.Helper()
	folder := filepath.Join(repository, ".git", "worktrees", name)
	writeFile(t, filepath.Join(folder, "commondir"), "../..\n")
	writeFile(t, filepath.Join(folder, "gitdir"), filepath.Join(worktree, ".git")+"\n")
	writeFile(t, filepath.Join(worktree, ".git"), "gitdir: "+gitFile+"\n")
}

func TestCommonGitDirectory(t *testing.T) {
	root := t.TempDir()
	repository := filepath.Join(root, "repository")
	absoluteWorktree := filepath.Join(root, "absolute")
	linkWorktree(t, repository, "absolute", absoluteWorktree, filepath.Join(repository, ".git", "worktrees", "absolute"))
	relativeWorktree := filepath.Join(root, "relative")
	linkWorktree(t, repository, "relative", relativeWorktree, "../repository/.git/worktrees/relative")
	submodule := filepath.Join(root, "submodule")
	writeFile(t, filepath.Join(repository, ".git", "modules", "library", "config"), "[core]\n\tworktree = ../../../../submodule\n")
	writeFile(t, filepath.Join(submodule, ".git"), "gitdir: "+filepath.Join(repository, ".git", "modules", "library"))

	cases := []struct {
		name      string
		directory string
		expected  string
	}{
		{"a repository", repository, filepath.Join(repository, ".git")},
		{"a worktree pointing to an absolute path", absoluteWorktree, filepath.Join(repository, ".git")},
		{"a worktree pointing to a relative path", relativeWorktree, filepath.Join(repository, ".git")},
		{"a submodule", submodule, filepath.Join(repository, ".git", "modules", "library")},
		{"a folder outside git", t.TempDir(), ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := CommonGitDirectory(testCase.directory); got != testCase.expected {
				t.Fatalf("CommonGitDirectory = %q, want %q", got, testCase.expected)
			}
		})
	}
}

// An agent writes its worktree and the git folder of its repository: what it
// writes there must not open another folder to its next start.
func TestTheGitFilesAnAgentWritesCannotWidenItsSandbox(t *testing.T) {
	root := t.TempDir()
	repository := filepath.Join(root, "repository")
	worktree := filepath.Join(root, "worktree")
	linkWorktree(t, repository, "feature", worktree, filepath.Join(repository, ".git", "worktrees", "feature"))
	home := filepath.Join(root, "home")
	other := filepath.Join(root, "other")
	writeFile(t, filepath.Join(other, ".git", "HEAD"), "ref: refs/heads/main\n")
	writeFile(t, filepath.Join(other, ".git", "worktrees", "theirs", "gitdir"), filepath.Join(root, "theirs", ".git")+"\n")
	writeFile(t, filepath.Join(other, ".git", "modules", "library", "config"), "[core]\n\tworktree = ../../../../library\n")

	attacks := []struct {
		name  string
		write func()
	}{
		{"a commondir leading to the home folder", func() {
			writeFile(t, filepath.Join(repository, ".git", "worktrees", "feature", "commondir"), home+"\n")
		}},
		{"a .git file leading to the worktree of another repository", func() {
			writeFile(t, filepath.Join(worktree, ".git"), "gitdir: "+filepath.Join(other, ".git", "worktrees", "theirs")+"\n")
		}},
		{"a .git file leading to the git folder of another repository", func() {
			writeFile(t, filepath.Join(worktree, ".git"), "gitdir: "+filepath.Join(other, ".git")+"\n")
		}},
		{"a .git file leading to a submodule of another repository", func() {
			writeFile(t, filepath.Join(worktree, ".git"), "gitdir: "+filepath.Join(other, ".git", "modules", "library")+"\n")
		}},
		{"a folder of its own, out of the layout of git, naming the worktree back", func() {
			forged := filepath.Join(repository, ".git", "forged")
			writeFile(t, filepath.Join(forged, "gitdir"), filepath.Join(worktree, ".git")+"\n")
			writeFile(t, filepath.Join(forged, "commondir"), other+"\n")
			writeFile(t, filepath.Join(worktree, ".git"), "gitdir: "+forged+"\n")
		}},
	}
	for _, attack := range attacks {
		t.Run(attack.name, func(t *testing.T) {
			linkWorktree(t, repository, "feature", worktree, filepath.Join(repository, ".git", "worktrees", "feature"))
			attack.write()
			for _, folder := range NewSandbox(worktree, "").WritableFolders {
				if folder != filepath.Join(repository, ".git") {
					t.Fatalf("writable folders = %q: the agent opened %q", NewSandbox(worktree, "").WritableFolders, folder)
				}
			}
		})
	}
}

func TestTheSandboxOfAWorktreeAllowsItsRepositoryAndTheExistingCaches(t *testing.T) {
	root := t.TempDir()
	repository := filepath.Join(root, "repository")
	worktree := filepath.Join(root, "worktree")
	linkWorktree(t, repository, "feature", worktree, filepath.Join(repository, ".git", "worktrees", "feature"))
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(filepath.Join(home, ".npm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "go", "pkg", "mod"), 0o755); err != nil {
		t.Fatal(err)
	}

	sandbox := NewSandbox(worktree, home)

	if expected := []string{filepath.Join(repository, ".git")}; !slices.Equal(sandbox.WritableFolders, expected) {
		t.Fatalf("writable folders = %q, want %q", sandbox.WritableFolders, expected)
	}
	if expected := []string{filepath.Join(home, ".npm"), filepath.Join(home, "go", "pkg", "mod")}; !slices.Equal(sandbox.CacheFolders, expected) {
		t.Fatalf("cache folders = %q, want %q", sandbox.CacheFolders, expected)
	}
	for _, folder := range slices.Concat(sandbox.WritableFolders, sandbox.CacheFolders) {
		if folder == home {
			t.Fatal("the home folder itself is never writable")
		}
	}
}

func TestTheSandboxOfARepositoryAddsNothingForItsOwnGitFolder(t *testing.T) {
	repository := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repository, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	if sandbox := NewSandbox(repository, ""); len(sandbox.WritableFolders) != 0 {
		t.Fatalf("writable folders = %q, want none: the working directory is writable already", sandbox.WritableFolders)
	}
}

// confinableProvider is an agent whose catalog tells whether it can be
// sandboxed.
type confinableProvider struct {
	namedProvider
	sandboxable bool
}

func (provider confinableProvider) Catalog() Catalog {
	return Catalog{Sandboxable: provider.sandboxable}
}

func TestTheServiceSandboxesAnAgentAsChosenWhenItCanBe(t *testing.T) {
	cases := []struct {
		name        string
		sandboxable bool
		sandboxed   bool
		choice      domain.SandboxChoice
		expected    bool
	}{
		{"asked for in the options", true, true, domain.SandboxChoiceDefault, true},
		{"not asked for in the options", true, false, domain.SandboxChoiceDefault, false},
		{"asked for this agent alone, with the setting off", true, false, domain.SandboxChoiceOn, false},
		{"asked for this agent, with the setting on", true, true, domain.SandboxChoiceOn, true},
		{"left out for this agent alone", true, true, domain.SandboxChoiceOff, false},
		{"asked for on a system without a sandbox", false, true, domain.SandboxChoiceOn, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			provider := confinableProvider{namedProvider{"claude-code", "claude"}, testCase.sandboxable}
			service := NewService(NewRegistry(provider), memorySettings{}, nil)
			if err := service.SaveOptions("claude-code", Options{Sandboxed: testCase.sandboxed}); err != nil {
				t.Fatal(err)
			}

			if got := service.Sandbox("claude-code", t.TempDir(), testCase.choice) != nil; got != testCase.expected {
				t.Fatalf("sandboxed = %v, want %v", got, testCase.expected)
			}
		})
	}
}
