package worktrees

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// exposedRepository is a repository an agent in a sandbox may write, beside a
// folder it may not.
func exposedRepository(t *testing.T) (repository string, outside string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the sandbox of this test takes rights away from the user")
	}
	repository, outside = gittest.NewRepository(t), t.TempDir()
	gittest.WriteFile(t, outside, "profile", "# the profile of the user\n")
	gittest.WriteFile(t, outside, "folder/kept", "kept\n")
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Exposed: func(path string) bool { return path == repository || strings.HasPrefix(path, repository+"/") },
		Confine: func(gitcommand.Workplace) (gitcommand.Sandbox, error) { return gittest.Sandbox{Closed: outside}, nil },
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	return repository, outside
}

func replaceByLink(t *testing.T, path string, target string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

func expectUntouched(t *testing.T, outside string) {
	t.Helper()
	names := []string{}
	if err := filepath.WalkDir(outside, func(path string, _ os.DirEntry, err error) error {
		names = append(names, strings.TrimPrefix(path, outside))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(names, " "); got != " /folder /folder/kept /profile" {
		t.Errorf("outside, there is %q", got)
	}
	if content, err := os.ReadFile(filepath.Join(outside, "profile")); err != nil || string(content) != "# the profile of the user\n" {
		t.Errorf("the profile holds %q, %v", content, err)
	}
}

func TestAnExclusionFollowsNoLink(t *testing.T) {
	for entry, target := range map[string]string{".git/info/exclude": "profile", ".git/info": "folder"} {
		repository, outside := exposedRepository(t)
		replaceByLink(t, filepath.Join(repository, filepath.FromSlash(entry)), filepath.Join(outside, target))
		_ = NewManager().ExcludeFromGit(context.Background(), repository, "planted")
		expectUntouched(t, outside)
	}
}

func TestAnExclusionIsAddedWhereAgentsWrite(t *testing.T) {
	repository, _ := exposedRepository(t)
	for range 2 {
		if err := NewManager().ExcludeFromGit(context.Background(), repository, "/mine"); err != nil {
			t.Fatal(err)
		}
	}
	content, err := os.ReadFile(filepath.Join(repository, ".git", "info", "exclude"))
	if err != nil || strings.Count(string(content), "/mine\n") != 1 || !strings.HasPrefix(string(content), "#") {
		t.Errorf("the exclusions are %q, %v", content, err)
	}
}

func TestAWorktreeIsNotMadeThroughALink(t *testing.T) {
	repository, outside := exposedRepository(t)
	replaceByLink(t, filepath.Join(repository, "places"), filepath.Join(outside, "folder"))
	_, err := NewManager().Create(context.Background(), CreateRequest{
		RepositoryPath: repository, Title: "Fresh work", BaseBranch: "main", Directory: filepath.Join(repository, "places"),
	})
	if err == nil {
		t.Error("the worktree was made")
	}
	expectUntouched(t, outside)
}

func TestAWorktreeIsMadeInsideItsRepository(t *testing.T) {
	repository, _ := exposedRepository(t)
	manager := NewManager()
	created, err := manager.Create(context.Background(), CreateRequest{
		RepositoryPath: repository, Title: "Fresh work", BaseBranch: "main", Directory: filepath.Join(repository, "places"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := gittest.Run(t, created.Path, "status", "--porcelain"); got != "" {
		t.Errorf("the worktree has changes: %q", got)
	}
	if err := manager.Remove(context.Background(), RemoveRequest{RepositoryPath: repository, WorktreePath: created.Path, Force: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(created.Path); err == nil {
		t.Error("the worktree is left")
	}
}

// An agent may commit a folder that is a link.
func TestASharedFileIsNotCopiedThroughALink(t *testing.T) {
	repository, outside := exposedRepository(t)
	gittest.WriteFile(t, repository, "settings/secret", "secret\n")
	gittest.Run(t, repository, "switch", "--quiet", "-c", "planted")
	if err := os.Rename(filepath.Join(repository, "settings"), filepath.Join(repository, "aside")); err != nil {
		t.Fatal(err)
	}
	replaceByLink(t, filepath.Join(repository, "settings"), filepath.Join(outside, "folder"))
	gittest.Run(t, repository, "add", "settings")
	gittest.Run(t, repository, "commit", "--quiet", "--message", "link")
	gittest.Run(t, repository, "switch", "--quiet", "main")
	if err := os.Rename(filepath.Join(repository, "aside"), filepath.Join(repository, "settings")); err != nil {
		t.Fatal(err)
	}
	places := t.TempDir()
	_, err := NewManager().Create(context.Background(), CreateRequest{
		RepositoryPath: repository, Title: "Fresh work", BaseBranch: "planted", Directory: places, SharedFiles: []string{"settings/secret"},
	})
	if err == nil {
		t.Error("the copy went somewhere")
	}
	expectUntouched(t, outside)
}

func TestARemovalFollowsNoLink(t *testing.T) {
	repository, outside := exposedRepository(t)
	replaceByLink(t, filepath.Join(repository, "places"), outside)
	_ = NewManager().Remove(context.Background(), RemoveRequest{
		RepositoryPath: repository, WorktreePath: filepath.Join(repository, "places", "folder"), Force: true,
	})
	expectUntouched(t, outside)
}
