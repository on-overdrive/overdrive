package gitcommand

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	// oncePrefix starts the name of a repository that serves one command.
	oncePrefix = "once-"
	// onceLifetime is far longer than any command: one older than that was left
	// by a stop of Overdrive.
	onceLifetime = 24 * time.Hour
	zeroObject   = "0"
)

// ownOptions hold in a repository of Overdrive: no hook, nothing after the
// command, packs rather than loose objects, and no look at the references of
// the repository it borrows the objects of, which its configuration rules.
var ownOptions = slices.Concat(hooksOff, []string{
	"-c", "gc.auto=0", "-c", "maintenance.auto=false", "-c", "tag.gpgSign=false", "-c", "protocol.ext.allow=never",
	"-c", "fetch.unpackLimit=1", "-c", "core.alternateRefsCommand=true",
})

// ownRepository stands for a repository an agent in a sandbox may write, for a
// command that has to run outside the sandbox, with the credentials or the keys
// of the user. git follows the links it finds in a git folder, and the agent
// may have left some: outside the sandbox, git only writes to this repository,
// in a folder of Overdrive. What it wrote there is then brought to the other
// one from inside the sandbox.
type ownRepository struct {
	protection *protection
	runner     *Runner
	// directory is where the commands run: remotes may be relative to it.
	directory string
	folder    string
	// settings are those of the repository, kept or not.
	settings   []setting
	shallow    []byte
	references map[string]reference
	branches   map[string][]setting
}

// reference is what a name leads to: an object, or another name.
type reference struct {
	object string
	target string
	// checkout is where a branch is checked out, empty for nowhere.
	checkout string
}

// openOwn makes the repository that stands for the one of a runner. It has to
// be discarded.
func (protection *protection) openOwn(ctx context.Context, runner *Runner) (*ownRepository, error) {
	parent := protection.configurations.folder
	if err := os.MkdirAll(parent, privateDirectoryMode); err != nil {
		return nil, err
	}
	folder, err := os.MkdirTemp(parent, oncePrefix)
	if err != nil {
		return nil, err
	}
	own := &ownRepository{protection: protection, runner: runner, directory: runner.workingDirectory, folder: folder}
	if err := own.fill(ctx); err != nil {
		own.discard()
		return nil, fmt.Errorf("preparing a copy of the repository: %w", err)
	}
	return own, nil
}

func (own *ownRepository) discard() { _ = os.RemoveAll(own.folder) }

// removeForgotten removes the repositories a stop of Overdrive left.
func removeForgotten(folder string) {
	// Only a pattern that is wrong fails.
	left, _ := filepath.Glob(filepath.Join(folder, oncePrefix+"*"))
	for _, path := range left {
		if information, err := os.Lstat(path); err == nil && time.Since(information.ModTime()) > onceLifetime {
			_ = os.RemoveAll(path)
		}
	}
}

func (own *ownRepository) write(name string, content []byte) error {
	path := filepath.Join(own.folder, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), privateDirectoryMode); err != nil {
		return err
	}
	return os.WriteFile(path, content, privateFileMode)
}

func (own *ownRepository) fill(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Join(own.folder, "refs"), privateDirectoryMode); err != nil {
		return err
	}
	settings, err := readSettings(ctx, own.directory)
	if err != nil {
		return err
	}
	own.settings = ofRepository(settings)
	if err := own.write(configurationName, writeConfiguration(settings, keepsInOwn, true)); err != nil {
		return err
	}
	head := []byte("ref: refs/heads/main\n")
	layout, found := locateRepository(own.directory)
	if found {
		if layout.worktree != "" {
			own.directory = layout.worktree
		}
		if head, err = own.copyRepository(ctx, layout); err != nil {
			return err
		}
	}
	if err := own.write("HEAD", head); err != nil {
		return err
	}
	own.branches, err = own.branchSettings(ctx)
	return err
}

// keepsInOwn leaves out how the repository is stored, which is not how its
// stand-in is, and the files whose settings are listed already.
func keepsInOwn(setting setting) bool {
	section, _, _ := setting.nameParts()
	switch strings.ToLower(section) {
	case "include", "includeif", "hook":
		return false
	}
	if setting.kind() == "extensions.refstorage" {
		return false
	}
	switch setting.scope {
	case "local", "worktree":
		return forWriting(setting)
	case "global", "system":
		// Resolved there, as some hold for the folder of a repository only.
		return true
	default:
		// git gets those of the command line and of the variables again.
		return false
	}
}

// copyRepository copies what names the commits, and borrows the objects. It
// returns what the checkout is on.
func (own *ownRepository) copyRepository(ctx context.Context, layout repositoryLayout) ([]byte, error) {
	if err := own.write(alternatesFile, alternateTo(layout.commonDirectory)); err != nil {
		return nil, err
	}
	var err error
	if own.shallow, err = readRegular(filepath.Join(layout.commonDirectory, "shallow")); err != nil {
		return nil, err
	}
	if len(own.shallow) > 0 {
		if err := own.write("shallow", own.shallow); err != nil {
			return nil, err
		}
	}
	reading := NewRunner(own.directory)
	listed, err := reading.Run(ctx, "for-each-ref", "--format="+referenceFormat)
	if err != nil {
		return nil, err
	}
	own.references = parseReferences(listed)
	var packed bytes.Buffer
	for _, name := range sortedNames(own.references) {
		each := own.references[name]
		if each.target == "" {
			packed.WriteString(each.object + " " + name + "\n")
		} else if err := own.write(name, []byte("ref: "+each.target+"\n")); err != nil {
			return nil, err
		}
	}
	if err := own.write("packed-refs", packed.Bytes()); err != nil {
		return nil, err
	}
	branch, err := reading.Run(ctx, "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		commit, err := reading.Run(ctx, "rev-parse", "--verify", "HEAD")
		return []byte(strings.TrimSpace(commit) + "\n"), err
	}
	branch = strings.TrimSpace(branch)
	return []byte("ref: " + branch + "\n"), own.copyHistory(layout, branch)
}

// copyHistory copies the history of a branch and of its copies of the remotes:
// git push may ask whether the branch saw what it replaces there.
func (own *ownRepository) copyHistory(layout repositoryLayout, branch string) error {
	names := []string{branch}
	suffix := "/" + strings.TrimPrefix(branch, "refs/heads/")
	for name := range own.references {
		if strings.HasPrefix(name, remoteReferences) && strings.HasSuffix(name, suffix) {
			names = append(names, name)
		}
	}
	for _, name := range names {
		history, err := readRegular(filepath.Join(layout.commonDirectory, "logs", filepath.FromSlash(name)))
		if err == nil && len(history) > 0 {
			err = own.write("logs/"+name, history)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// readRegular reads a file that may be missing. Anything else could make the
// read wait for ever.
func readRegular(path string) ([]byte, error) {
	information, err := os.Stat(path)
	if err != nil || !information.Mode().IsRegular() {
		return nil, nil
	}
	return os.ReadFile(path)
}

// git runs a command in the repository of Overdrive.
func (own *ownRepository) git(ctx context.Context, input io.Reader, variables []string, arguments ...string) (string, error) {
	return execute(ctx, own.directory, input, invocation{
		arguments: slices.Concat(ownOptions, arguments),
		environment: append([]string{
			"GIT_DIR=" + own.folder, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		}, variables...),
	})
}

const referenceFormat = "%(objectname) %(refname) %(symref) %(worktreepath)"

func parseReferences(listed string) map[string]reference {
	references := map[string]reference{}
	for line := range strings.Lines(listed) {
		// No name of a reference holds a space.
		fields := strings.SplitN(strings.TrimRight(line, "\r\n"), " ", 4)
		if len(fields) == 4 {
			references[fields[1]] = reference{object: fields[0], target: fields[2], checkout: fields[3]}
		}
	}
	return references
}

func sortedNames(references map[string]reference) []string {
	names := make([]string, 0, len(references))
	for name := range references {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// branchSettings lists the settings of each branch.
func (own *ownRepository) branchSettings(ctx context.Context) (map[string][]setting, error) {
	output, err := own.git(ctx, nil, nil, "config", "--file", filepath.Join(own.folder, configurationName), "--list", "-z")
	if err != nil {
		return nil, err
	}
	branches := map[string][]setting{}
	for entry := range strings.SplitSeq(output, "\x00") {
		name, value, _ := strings.Cut(entry, "\n")
		each := setting{name: name, value: value}
		if section, branch, _ := each.nameParts(); section == branchSection && branch != "" {
			branches[branch] = append(branches[branch], each)
		}
	}
	return branches, nil
}
