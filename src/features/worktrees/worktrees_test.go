package worktrees

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Fix the login bug":           "fix-the-login-bug",
		"  Ajouter l'écran Résumé !!": "ajouter-l-ecran-resume",
		"🚀":                           "task",
		strings.Repeat("long ", 20):   "long-long-long-long-long-long-long-long-long-lon",
	}
	for title, expected := range cases {
		if slug := Slugify(title); slug != expected {
			t.Errorf("Slugify(%q) = %q, want %q", title, slug, expected)
		}
	}
}

func TestUniqueName(t *testing.T) {
	taken := map[string]bool{"task": true, "task-2": true}
	if name := uniqueName("task", func(candidate string) bool { return taken[candidate] }); name != "task-3" {
		t.Fatalf("uniqueName() = %q, want task-3", name)
	}
}

func TestParseWorktreeList(t *testing.T) {
	output := "worktree /repository\nHEAD 1111\nbranch refs/heads/main\n\n" +
		"worktree /repository.worktrees/fix\nHEAD 2222\nbranch refs/heads/fix\nlocked\n\n" +
		"worktree /repository.worktrees/detached\nHEAD 3333\ndetached\nprunable gitdir file points to non-existent location\n"

	expected := []ListedWorktree{
		{Path: "/repository", Head: "1111", Branch: "main"},
		{Path: "/repository.worktrees/fix", Head: "2222", Branch: "fix", Locked: true},
		{Path: "/repository.worktrees/detached", Head: "3333", Detached: true, Prunable: true},
	}
	if worktrees := parseWorktreeList(output); !reflect.DeepEqual(worktrees, expected) {
		t.Fatalf("parseWorktreeList() = %+v, want %+v", worktrees, expected)
	}
}

func TestCreateCopiesSharedFilesAndRemoveProtectsUnmergedBranch(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, ".env", "SECRET=1\n")
	manager := NewManager()
	ctx := context.Background()

	worktree, err := manager.Create(ctx, CreateRequest{
		RepositoryPath: repository,
		BaseBranch:     "main",
		Directory:      filepath.Join(t.TempDir(), "worktrees"),
		Title:          "Add the login screen",
		StartPoint:     StartPoint{Kind: StartPointKindBase},
		SharedFiles:    []string{".env", "missing.txt"},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if worktree.Branch != "add-the-login-screen" {
		t.Fatalf("branch = %q, want add-the-login-screen", worktree.Branch)
	}
	if content, err := os.ReadFile(filepath.Join(worktree.Path, ".env")); err != nil || string(content) != "SECRET=1\n" {
		t.Fatalf("shared .env = %q, %v", content, err)
	}

	gittest.WriteFile(t, worktree.Path, "login.txt", "login\n")
	gittest.Run(t, worktree.Path, "add", "login.txt")
	gittest.Run(t, worktree.Path, "commit", "--message", "add login")

	err = manager.Remove(ctx, RemoveRequest{
		RepositoryPath: repository, WorktreePath: worktree.Path, Branch: worktree.Branch,
		BaseBranch: "main", DeleteBranch: true,
	})
	if !failures.Is(err, failures.KindUnmergedBranch) {
		t.Fatalf("Remove() error = %v, want an unmerged branch failure", err)
	}

	err = manager.Remove(ctx, RemoveRequest{
		RepositoryPath: repository, WorktreePath: worktree.Path, Branch: worktree.Branch,
		BaseBranch: "main", DeleteBranch: true, Force: true,
	})
	if err != nil {
		t.Fatalf("forced Remove() error = %v", err)
	}
	if _, err := os.Stat(worktree.Path); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists: %v", err)
	}
}

func TestCreateGivesASecondTaskWithTheSameTitleItsOwnBranch(t *testing.T) {
	repository := gittest.NewRepository(t)
	manager := NewManager()
	request := CreateRequest{
		RepositoryPath: repository, BaseBranch: "main", Directory: t.TempDir(),
		Title: "Refactor", StartPoint: StartPoint{Kind: StartPointKindBase},
	}

	first, err := manager.Create(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := manager.Create(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if first.Branch == second.Branch || first.Path == second.Path {
		t.Fatalf("both tasks share %s at %s", first.Branch, first.Path)
	}
}

func TestExcludeFromGitIsIdempotent(t *testing.T) {
	repository := gittest.NewRepository(t)
	manager := NewManager()

	for range 2 {
		if err := manager.ExcludeFromGit(context.Background(), repository, ".overdrive/"); err != nil {
			t.Fatal(err)
		}
	}

	content, _ := os.ReadFile(filepath.Join(repository, ".git", "info", "exclude"))
	if strings.Count(string(content), ".overdrive/") != 1 {
		t.Fatalf("exclude file:\n%s", content)
	}
}

func TestRemoveIgnoresCopiedSharedFilesButKeepsRealChanges(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, ".env", "SECRET=1\n")
	manager := NewManager()
	ctx := context.Background()
	create := func(title string) Worktree {
		worktree, err := manager.Create(ctx, CreateRequest{
			RepositoryPath: repository, BaseBranch: "main", Directory: t.TempDir(),
			Title: title, StartPoint: StartPoint{Kind: StartPointKindBase}, SharedFiles: []string{".env"},
		})
		if err != nil {
			t.Fatal(err)
		}
		return worktree
	}

	clean := create("Only shared files")
	err := manager.Remove(ctx, RemoveRequest{RepositoryPath: repository, WorktreePath: clean.Path, SharedFiles: []string{".env"}})
	if err != nil {
		t.Fatalf("Remove() of a worktree holding only shared files = %v", err)
	}

	edited := create("Real change")
	gittest.WriteFile(t, edited.Path, "README.md", "edited\n")
	err = manager.Remove(ctx, RemoveRequest{RepositoryPath: repository, WorktreePath: edited.Path, SharedFiles: []string{".env"}})
	if !failures.Is(err, failures.KindConflict) {
		t.Fatalf("Remove() of an edited worktree = %v, want a conflict", err)
	}
}

func TestCreateSkipsThePathOfAnotherTaskWhoseFolderIsGone(t *testing.T) {
	repository := gittest.NewRepository(t)
	directory := t.TempDir()
	request := CreateRequest{
		RepositoryPath: repository, BaseBranch: "main", Directory: directory,
		Title: "Gone", StartPoint: StartPoint{Kind: StartPointKindBase},
		TakenPaths: []string{filepath.Join(directory, "gone")},
	}
	worktree, err := NewManager().Create(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(worktree.Path) == "gone" {
		t.Fatalf("path %s belongs to another task", worktree.Path)
	}
}

func TestRemoveFinishesAWorktreeLeftHalfRemoved(t *testing.T) {
	repository := gittest.NewRepository(t)
	manager := NewManager()
	ctx := context.Background()
	worktree, err := manager.Create(ctx, CreateRequest{
		RepositoryPath: repository, BaseBranch: "main", Directory: t.TempDir(),
		Title: "Half removed", StartPoint: StartPoint{Kind: StartPointKindBase},
	})
	if err != nil {
		t.Fatal(err)
	}
	// What git leaves when a process keeps it from removing the folder.
	gittest.Run(t, repository, "worktree", "remove", "--force", worktree.Path)
	if err := os.Mkdir(worktree.Path, 0o700); err != nil {
		t.Fatal(err)
	}
	gittest.WriteFile(t, worktree.Path, "build.log", "left\n")
	request := RemoveRequest{
		RepositoryPath: repository, WorktreePath: worktree.Path,
		Branch: worktree.Branch, BaseBranch: "main", DeleteBranch: true,
	}

	if err := manager.Remove(ctx, request); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("Remove() of a folder holding files = %v, want a conflict", err)
	}
	request.Force = true
	if err := manager.Remove(ctx, request); err != nil {
		t.Fatalf("Remove() forced = %v", err)
	}
	if _, err := os.Stat(worktree.Path); !os.IsNotExist(err) {
		t.Fatalf("the folder is left: %v", err)
	}
	if branches := gittest.Run(t, repository, "branch", "--list", worktree.Branch); strings.TrimSpace(branches) != "" {
		t.Fatalf("branch %s is left", worktree.Branch)
	}
}

func TestCurrentBranchFollowsTheCheckout(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "switch", "--create", "feat/plugins")
	if branch, err := CurrentBranch(repository); err != nil || branch != "feat/plugins" {
		t.Fatalf("repository branch = %q, %v", branch, err)
	}

	worktree := filepath.Join(t.TempDir(), "worktree")
	gittest.Run(t, repository, "worktree", "add", "-b", "other", worktree)
	if branch, err := CurrentBranch(worktree); err != nil || branch != "other" {
		t.Fatalf("worktree branch = %q, %v", branch, err)
	}

	gittest.Run(t, repository, "switch", "--detach", "HEAD")
	hash := strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "--short=7", "HEAD"))
	if branch, err := CurrentBranch(repository); err != nil || branch != hash {
		t.Fatalf("detached branch = %q, want %q, %v", branch, hash, err)
	}

	if _, err := CurrentBranch(t.TempDir()); err == nil {
		t.Fatal("a plain folder has a branch")
	}
}

func TestOpensARemoteBranchInAWorktreeTrackingIt(t *testing.T) {
	origin := gittest.NewRepository(t)
	gittest.Run(t, origin, "branch", "feat/plugins")
	clone := filepath.Join(t.TempDir(), "clone")
	gittest.Run(t, filepath.Dir(clone), "clone", "--quiet", origin, clone)
	manager := NewManager()
	request := CreateRequest{
		RepositoryPath: clone, BaseBranch: "main", Directory: t.TempDir(), Title: "feat/plugins",
		StartPoint: StartPoint{Kind: StartPointKindExistingBranch, Value: "origin/feat/plugins"},
	}

	worktree, err := manager.Create(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if worktree.Branch != "feat/plugins" {
		t.Fatalf("branch = %q", worktree.Branch)
	}
	upstream := strings.TrimSpace(gittest.Run(t, worktree.Path, "rev-parse", "--abbrev-ref", "@{upstream}"))
	if upstream != "origin/feat/plugins" {
		t.Fatalf("upstream = %q", upstream)
	}

	_, err = manager.Create(context.Background(), request)
	if !failures.Is(err, failures.KindConflict) {
		t.Fatalf("opening it twice: %v", err)
	}
	request.StartPoint.Value = "origin/missing"
	if _, err := manager.Create(context.Background(), request); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("missing branch: %v", err)
	}
}

func TestABranchHeldByAWorktreeWhoseFolderIsGoneOpensAgain(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.Run(t, repository, "branch", "feature")
	manager := NewManager()
	ctx := context.Background()
	request := CreateRequest{
		RepositoryPath: repository, BaseBranch: "main", Directory: t.TempDir(), Title: "feature",
		StartPoint: StartPoint{Kind: StartPointKindExistingBranch, Value: "feature"},
	}
	worktree, err := manager.Create(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Create(ctx, request); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("opening it twice: %v", err)
	}
	// Git names the folder by its real path: on macOS, /var is /private/var.
	created, err := filepath.EvalSymlinks(worktree.Path)
	if err != nil {
		t.Fatal(err)
	}
	holder, err := manager.CheckedOutAt(ctx, repository, "feature")
	if err != nil || !samePath(holder, created) {
		t.Fatalf("CheckedOutAt = %q, %v, want %q", holder, err, created)
	}

	if err := os.RemoveAll(worktree.Path); err != nil {
		t.Fatal(err)
	}
	if holder, err := manager.CheckedOutAt(ctx, repository, "feature"); err != nil || holder != "" {
		t.Fatalf("a worktree whose folder is gone holds nothing: %q, %v", holder, err)
	}
	if _, err := manager.Create(ctx, request); err != nil {
		t.Fatalf("the branch stays held by a worktree whose folder is gone: %v", err)
	}
}

func TestRemovalRisksCountWhatWouldBeLost(t *testing.T) {
	source := gittest.NewRepository(t)
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.Run(t, filepath.Dir(origin), "clone", "--quiet", "--bare", source, origin)
	repository := filepath.Join(t.TempDir(), "repository")
	gittest.Run(t, filepath.Dir(repository), "clone", "--quiet", origin, repository)
	gittest.WriteFile(t, repository, ".env", "SECRET=1\n")
	manager := NewManager()
	ctx := context.Background()
	worktree, err := manager.Create(ctx, CreateRequest{
		RepositoryPath: repository, BaseBranch: "main", Directory: t.TempDir(),
		Title: "Risky", StartPoint: StartPoint{Kind: StartPointKindBase}, SharedFiles: []string{".env"},
	})
	if err != nil {
		t.Fatal(err)
	}
	request := RemoveRequest{RepositoryPath: repository, WorktreePath: worktree.Path, Branch: worktree.Branch, BaseBranch: "main", SharedFiles: []string{".env"}}

	if risks := manager.RemovalRisks(ctx, request); risks.UncommittedFiles != 0 || risks.UnpushedCommits != 0 || risks.LostCommits != 0 {
		t.Fatalf("risks of a fresh worktree = %+v", risks)
	}

	gittest.WriteFile(t, worktree.Path, "feature.txt", "feature\n")
	gittest.Run(t, worktree.Path, "add", "feature.txt")
	gittest.Run(t, worktree.Path, "commit", "--quiet", "--message", "add feature")
	gittest.WriteFile(t, worktree.Path, "README.md", "edited\n")
	gittest.WriteFile(t, worktree.Path, "notes.txt", "notes\n")

	risks := manager.RemovalRisks(ctx, request)
	if risks.UncommittedFiles != 2 || risks.UnpushedCommits != 1 || risks.LostCommits != 1 {
		t.Fatalf("risks of a changed worktree = %+v", risks)
	}

	gittest.Run(t, worktree.Path, "push", "--quiet", "--set-upstream", "origin", worktree.Branch)
	if risks := manager.RemovalRisks(ctx, request); risks.UnpushedCommits != 0 || risks.LostCommits != 0 {
		t.Fatalf("risks once pushed = %+v", risks)
	}
}

func TestRestoreChecksOutAWorktreeRemovedBehindOverdrivesBack(t *testing.T) {
	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, ".env", "SECRET=1\n")
	manager := NewManager()
	ctx := context.Background()
	worktree, err := manager.Create(ctx, CreateRequest{
		RepositoryPath: repository,
		BaseBranch:     "main",
		Directory:      filepath.Join(t.TempDir(), "worktrees"),
		Title:          "Review",
		StartPoint:     StartPoint{Kind: StartPointKindBase},
		SharedFiles:    []string{".env"},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if manager.Missing(worktree.Path) {
		t.Fatal("Missing() = true for a checked out worktree")
	}

	gittest.Run(t, repository, "worktree", "remove", "--force", worktree.Path)
	if err := os.MkdirAll(worktree.Path, 0o755); err != nil {
		t.Fatal(err)
	}
	if !manager.Missing(worktree.Path) {
		t.Fatal("Missing() = false for the empty folder a removal leaves")
	}

	err = manager.Restore(ctx, RestoreRequest{
		RepositoryPath: repository,
		WorktreePath:   worktree.Path,
		Branch:         worktree.Branch,
		SharedFiles:    []string{".env"},
	})
	if err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	if manager.Missing(worktree.Path) {
		t.Fatal("Missing() = true after Restore()")
	}
	if content, err := os.ReadFile(filepath.Join(worktree.Path, ".env")); err != nil || string(content) != "SECRET=1\n" {
		t.Fatalf("shared .env = %q, %v", content, err)
	}
}

func TestRestoreTellsWhenTheBranchIsGone(t *testing.T) {
	repository := gittest.NewRepository(t)
	worktreePath := filepath.Join(t.TempDir(), "gone")

	err := NewManager().Restore(context.Background(), RestoreRequest{
		RepositoryPath: repository,
		WorktreePath:   worktreePath,
		Branch:         "deleted",
		StartPoint:     "origin/deleted",
	})

	if !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("Restore() error = %v, want notFound", err)
	}
}
