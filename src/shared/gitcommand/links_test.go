package gitcommand_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// outsideFolder holds what an agent in a sandbox may not write.
func outsideFolder(t *testing.T) string {
	t.Helper()
	outside := t.TempDir()
	gittest.WriteFile(t, outside, "profile", "# the profile of the user\n")
	gittest.WriteFile(t, outside, "folder/kept/file", "kept\n")
	return outside
}

// contentOf tells everything a folder holds.
func contentOf(t *testing.T, folder string) string {
	t.Helper()
	var content strings.Builder
	if err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		content.WriteString(strings.TrimPrefix(path, folder) + "\n")
		if entry.Type().IsRegular() {
			data, err := os.ReadFile(path)
			// Objects are not text.
			content.WriteString(strconv.Quote(string(data)) + "\n")
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return content.String()
}

// link replaces an entry of the git folder by a link that leads outside, as an
// agent may do. One in place of a folder keeps what was there.
func link(t *testing.T, path string, target string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skip("links need a right here:", err)
	}
}

// Nothing git writes for Overdrive may leave the repository by a link an agent
// put there. Whether the command succeeds does not matter.
func TestNoLinkLeadsAWriteOutside(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the sandbox of this test takes rights away from the user")
	}
	remoteLog := "logs/refs/remotes/origin/main"
	everyObject := func(t *testing.T, shared string, outside string) {
		for index := range 256 {
			path := filepath.Join(shared, "objects", string("0123456789abcdef"[index/16])+string("0123456789abcdef"[index%16]))
			if _, err := os.Stat(path); err != nil {
				link(t, path, filepath.Join(outside, "folder"))
			}
		}
	}
	configuration := func(t *testing.T, shared string, outside string) {
		content, err := os.ReadFile(filepath.Join(shared, "config"))
		if err != nil {
			t.Fatal(err)
		}
		gittest.WriteFile(t, outside, "configuration", string(content))
		link(t, filepath.Join(shared, "config"), filepath.Join(outside, "configuration"))
	}
	to := func(entry string, target string) func(*testing.T, string, string) {
		return func(t *testing.T, shared string, outside string) {
			link(t, filepath.Join(shared, filepath.FromSlash(entry)), filepath.Join(outside, filepath.FromSlash(target)))
		}
	}
	for name, route := range map[string]struct {
		plant     func(t *testing.T, shared string, outside string)
		arguments []string
		hookless  bool
	}{
		"reflog of a fetch":             {to(remoteLog, "profile"), []string{"fetch", "--quiet", "origin"}, false},
		"reflog of a push":              {to("logs/refs/remotes/origin/work", "profile"), []string{"push", "--quiet", "origin", "work"}, false},
		"reflog of a branch":            {to("logs/refs/heads/new", "profile"), []string{"branch", "new", "main"}, false},
		"reflog of a reference":         {to("logs/refs/heads/work", "profile"), []string{"update-ref", "refs/heads/work", "main"}, false},
		"reflog of a hookless commit":   {to("logs/HEAD", "profile"), []string{"commit", "--allow-empty", "--message", "$(planted)"}, true},
		"head of a renamed branch":      {to("HEAD.new", "profile"), []string{"branch", "--move", "main", "renamed"}, false},
		"lock of the head":              {to("HEAD.lock", "profile"), []string{"branch", "--move", "main", "renamed"}, false},
		"folder of a branch":            {to("refs/heads/x", "folder"), []string{"branch", "x/planted", "main"}, false},
		"folder of a tag":               {to("refs/tags/x", "folder"), []string{"tag", "x/planted", "main"}, false},
		"folder of the remote branches": {to("refs/remotes/origin", "folder"), []string{"fetch", "--quiet", "origin"}, false},
		"packed references":             {to("packed-refs", "profile"), []string{"fetch", "--prune", "--quiet", "origin"}, false},
		"configuration of a branch":     {to("config.lock", "profile"), []string{"branch", "--set-upstream-to=origin/main", "work"}, false},
		"configuration":                 {configuration, []string{"branch", "--set-upstream-to=origin/main", "work"}, false},
		"upstream of a push":            {configuration, []string{"push", "--quiet", "--set-upstream", "origin", "work"}, false},
		"deleted reference":             {to("packed-refs.lock", "profile"), []string{"update-ref", "-d", "refs/heads/work"}, false},
		"fetched commits":               {to("FETCH_HEAD", "profile"), []string{"fetch", "--quiet", "origin"}, false},
		"packs of a fetch":              {to("objects/pack", "folder"), []string{"fetch", "--quiet", "origin"}, false},
		"objects of a fetch":            {everyObject, []string{"fetch", "--quiet", "origin"}, false},
		"objects of a merged tree":      {everyObject, []string{"merge-tree", "--write-tree", "work", "other"}, false},
		"objects of a squashed commit":  {everyObject, []string{"commit-tree", "work^{tree}", "-p", "main", "-m", "squashed"}, false},
		"objects of a hookless commit":  {everyObject, []string{"commit", "--allow-empty", "--message", "more"}, true},
		"worktrees to forget":           {to("worktrees", "folder"), []string{"worktree", "prune"}, false},
		"index":                         {to("index", "profile"), []string{"read-tree", "HEAD"}, false},
		"previous head":                 {to("ORIG_HEAD", "profile"), []string{"merge", "--no-edit", "other"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			repository := gittest.NewRepository(t)
			remote := filepath.Join(t.TempDir(), "remote.git")
			gittest.Run(t, repository, "branch", "work")
			for _, branch := range []string{"work", "other"} {
				gittest.Run(t, repository, "switch", "--quiet", "-C", branch, "main")
				edit(t, repository, branch+".txt", branch)
			}
			gittest.Run(t, repository, "switch", "--quiet", "main")
			gittest.Run(t, repository, "clone", "--quiet", "--bare", repository, remote)
			gittest.Run(t, repository, "remote", "add", "origin", remote)
			gittest.Run(t, repository, "fetch", "--quiet", "origin")
			gittest.Run(t, repository, "pack-refs", "--all")
			gittest.Run(t, remote, "update-ref", "refs/heads/main", strings.TrimSpace(gittest.Run(t, repository, "rev-parse", "work")))
			more := strings.TrimSpace(gittest.Run(t, remote, "-c", "user.name=a", "-c", "user.email=b", "commit-tree", "-p", "work", "-m", "far", "work^{tree}"))
			gittest.Run(t, remote, "update-ref", "refs/heads/main", more)
			gittest.Run(t, remote, "update-ref", "-d", "refs/heads/other")
			local := strings.TrimSpace(gittest.Run(t, repository, "commit-tree", "-p", "work", "-m", "near", "work^{tree}"))
			gittest.Run(t, repository, "update-ref", "refs/heads/work", local)
			gittest.Run(t, repository, "config", "user.name", "a $(planted) b")
			outside := outsideFolder(t)
			route.plant(t, filepath.Join(repository, ".git"), outside)
			confine(t, gittest.Sandbox{Closed: outside})
			before := contentOf(t, outside)
			runner := gitcommand.NewRunner(repository)
			if route.hookless {
				runner = runner.WithoutHooks()
			}
			_, err := runner.Run(context.Background(), route.arguments...)
			if after := contentOf(t, outside); after != before {
				t.Errorf("git %v wrote outside, and gave %v:\n%s", route.arguments, err, after)
			}
		})
	}
}

// The same for what is signed outside, and for the folder Overdrive opens
// itself.
func TestSigningFollowsNoLink(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the sandbox of this test takes rights away from the user")
	}
	for _, entry := range []string{"logs/HEAD", "logs/refs/heads/main"} {
		repository := gittest.NewRepository(t)
		signAsUser(t, false)
		outside := outsideFolder(t)
		link(t, filepath.Join(repository, ".git", filepath.FromSlash(entry)), filepath.Join(outside, "profile"))
		confine(t, gittest.Sandbox{Closed: outside})
		before := contentOf(t, outside)
		_, _ = gitcommand.NewRunner(repository).Run(context.Background(), "commit", "--allow-empty", "--message", "$(planted)")
		if after := contentOf(t, outside); after != before {
			t.Errorf("signing wrote to %s:\n%s", entry, after)
		}
	}
}

func TestAFolderIsOpenedWithoutFollowingLinks(t *testing.T) {
	exposed, outside := t.TempDir(), outsideFolder(t)
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return true },
		Exposed: func(path string) bool {
			return path == exposed || strings.HasPrefix(path, exposed+string(filepath.Separator))
		},
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	folder, err := gitcommand.OpenFolder(exposed, filepath.Join("a", "b"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = folder.Close() }()
	link(t, filepath.Join(exposed, "a", "b", "file"), filepath.Join(outside, "profile"))
	before := contentOf(t, outside)
	if err := gitcommand.WriteFile(folder, "file", strings.NewReader("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(exposed, "a", "b", "file")); err != nil || string(got) != "mine\n" {
		t.Errorf("the file holds %q, %v", got, err)
	}
	link(t, filepath.Join(exposed, "linked"), filepath.Join(outside, "folder"))
	if opened, err := gitcommand.OpenFolder(filepath.Join(exposed, "linked"), "new", true); err == nil {
		_ = opened.Close()
		t.Error("a link was followed")
	}
	if contentOf(t, outside) != before {
		t.Error("something was written outside")
	}
}

func TestAFolderAnAgentMadeALinkIsRefused(t *testing.T) {
	root := t.TempDir()
	exposed, real := filepath.Join(root, "exposed"), filepath.Join(root, "real")
	for _, folder := range []string{filepath.Join(exposed, "worktree"), filepath.Join(real, "worktree")} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link(t, filepath.Join(exposed, "linked"), filepath.Join(real, "worktree"))
	link(t, filepath.Join(exposed, "way"), real)
	link(t, filepath.Join(root, "moved"), real)
	gitcommand.Protect(&gitcommand.Protection{
		Folder: t.TempDir(), TemporaryFolders: t.TempDir(), Applies: func(string) bool { return false },
		Exposed: func(path string) bool {
			return path == exposed || strings.HasPrefix(path, exposed+string(filepath.Separator))
		},
	})
	t.Cleanup(func() { gitcommand.Protect(nil) })
	for path, allowed := range map[string]bool{
		filepath.Join(exposed, "worktree"):        true,
		filepath.Join(exposed, "gone"):            true,
		filepath.Join(exposed, "linked"):          false,
		filepath.Join(exposed, "way", "worktree"): false,
		filepath.Join(root, "moved"):              true,
		filepath.Join(root, "moved", "worktree"):  true,
	} {
		if err := gitcommand.RequireUnlinked(path); (err == nil) != allowed {
			t.Errorf("RequireUnlinked(%s) = %v", path, err)
		}
	}
}
