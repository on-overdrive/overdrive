package gittest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	// plantedWorktree is the linked worktree the programs are planted in.
	plantedWorktree = "worktree"
	// EditedFile is a file of that worktree with a change not staged yet.
	EditedFile = "notes.txt"
	// PlantedBranch is checked out there; RivalBranch changed the same file.
	PlantedBranch = "feature"
	RivalBranch   = "rival"
)

// Planted is a repository whose configuration names programs everywhere git
// runs some. Each only adds its name to a marker file.
type Planted struct {
	// Repository is the main checkout, Worktree a linked one with a change not
	// staged yet.
	Repository string
	Worktree   string
	marker     string
	edits      int
}

// PlantPrograms builds a repository as an agent could leave it: it configures
// hooks, a file monitor, filters, diff and merge drivers and a signature check,
// and adds a nested repository whose git folder is not named .git, with a
// filter of its own.
func PlantPrograms(t *testing.T) *Planted {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("the planted programs are shell commands")
	}
	repository := NewRepository(t)
	planted := &Planted{
		Repository: repository,
		Worktree:   filepath.Join(t.TempDir(), plantedWorktree),
		marker:     filepath.Join(t.TempDir(), "marker"),
	}
	WriteFile(t, repository, EditedFile, "first\n")
	Run(t, repository, "add", ".")
	Run(t, repository, "commit", "--message", "notes")
	Run(t, repository, "branch", RivalBranch)
	Run(t, repository, "worktree", "add", "-b", PlantedBranch, planted.Worktree)
	worktree := planted.Worktree

	Run(t, worktree, "init", "--separate-git-dir="+filepath.Join(worktree, "storage"), "nested")
	nested := filepath.Join(worktree, "nested")
	WriteFile(t, nested, "inner.txt", "first\n")
	Run(t, nested, "add", ".")
	Run(t, nested, "commit", "--message", "nested")
	WriteFile(t, worktree, ".gitignore", "storage/\nhooks/\n")
	// It asks for the nested repository to be looked into, over the settings.
	WriteFile(t, worktree, ".gitmodules", "[submodule \"nested\"]\n\tpath = nested\n\turl = ./nested\n\tignore = none\n")
	WriteFile(t, worktree, ".gitattributes", "*.txt filter=planted diff=planted merge=planted\n")
	WriteFile(t, worktree, EditedFile, "feature\n")
	Run(t, worktree, "add", ".")
	Run(t, worktree, "commit", "--message", "feature")

	Run(t, repository, "switch", "--quiet", RivalBranch)
	WriteFile(t, repository, EditedFile, "rival\n")
	Run(t, repository, "commit", "--all", "--message", "rival")
	Run(t, repository, "switch", "--quiet", "main")

	Run(t, nested, "config", "filter.inner.clean", planted.program("nested-filter", "cat"))
	WriteFile(t, filepath.Join(worktree, "storage"), "info/attributes", "* filter=inner\n")
	for _, hook := range []string{"post-index-change", "reference-transaction"} {
		WriteFile(t, worktree, "hooks/"+hook, "#!/bin/sh\n"+planted.program("hook", "cat >/dev/null")+"\n")
		if err := os.Chmod(filepath.Join(worktree, "hooks", hook), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for key, value := range map[string]string{
		"core.hooksPath":          "hooks",
		"core.fsmonitor":          planted.program("file-monitor", "false"),
		"filter.planted.clean":    planted.program("filter", "cat"),
		"filter.planted.smudge":   planted.program("filter", "cat"),
		"diff.planted.textconv":   planted.program("text-conversion", "cat"),
		"merge.planted.driver":    planted.program("merge-driver", "false"),
		"gpg.program":             planted.program("signature", "false"),
		"log.showSignature":       "true",
		"submodule.nested.ignore": "none",
	} {
		Run(t, repository, "config", key, value)
	}
	planted.Edit(t)
	return planted
}

// program is a shell command that notes its name, then goes on with another.
func (planted *Planted) program(name string, command string) string {
	return "echo " + name + "${" + sandboxMark + ":+-confined} >> '" + filepath.ToSlash(planted.marker) + "'; " + command
}

// PlantHook adds a hook that notes its name, then goes on with a command.
func (planted *Planted) PlantHook(t *testing.T, name string, command string) {
	t.Helper()
	WriteFile(t, planted.Worktree, "hooks/"+name, "#!/bin/sh\n"+planted.program(name, command)+"\n")
	if err := os.Chmod(filepath.Join(planted.Worktree, "hooks", name), 0o755); err != nil {
		t.Fatal(err)
	}
}

// Edit changes the edited file and that of the nested repository again. Their
// sizes stay as they were committed: git has to read them to tell a change.
func (planted *Planted) Edit(t *testing.T) {
	t.Helper()
	planted.edits++
	later := time.Now().Add(time.Hour)
	for path, content := range map[string]string{
		EditedFile:         fmt.Sprintf("edit%03d\n", planted.edits),
		"nested/inner.txt": fmt.Sprintf("in%03d\n", planted.edits),
	} {
		WriteFile(t, planted.Worktree, path, content)
		if err := os.Chtimes(filepath.Join(planted.Worktree, path), later, later); err != nil {
			t.Fatal(err)
		}
	}
}

// Ran returns the names of the programs that ran since the last call, each
// once, as Confined gives them for those that ran in a Sandbox.
func (planted *Planted) Ran(t *testing.T) []string {
	t.Helper()
	content, err := os.ReadFile(planted.marker)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(planted.marker); err != nil {
		t.Fatal(err)
	}
	seen, names := map[string]bool{}, []string{}
	for _, name := range strings.Fields(string(content)) {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}
