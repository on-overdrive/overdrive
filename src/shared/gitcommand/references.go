package gitcommand

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ownedCommands change what the repository knows of its commits, or write files
// as they were committed: nothing they run is wanted.
var ownedCommands = []string{"checkout-index", "read-tree", "symbolic-ref", "tag", "update-ref"}

// forWriting keeps what a command that writes or reaches a remote needs of the
// repository. It has the settings of the user besides, with their programs.
var forWriting = selection{name: "writing", ofRepository: true, keeps: func(setting setting) bool {
	return isHarmless(setting) || writingSettings[setting.kind()] || isTrustedWay(setting)
}}

// writingSettings name no program either.
var writingSettings = map[string]bool{
	"author.email": true, "author.name": true, "branch.pushremote": true, "branch.rebase": true,
	"commit.gpgsign": true, "committer.email": true, "committer.name": true,
	"core.logallrefupdates": true, "core.sharedrepository": true,
	"credential.usehttppath": true, "credential.username": true,
	"extensions.partialclone": true, "fetch.prune": true, "fetch.prunetags": true, "fetch.writecommitgraph": true,
	"gpg.format": true, "http.extraheader": true, "http.postbuffer": true, "http.version": true,
	"push.autosetupremote": true, "push.default": true, "push.followtags": true, "push.useforceifincludes": true,
	"remote.mirror": true, "remote.partialclonefilter": true, "remote.promisor": true, "remote.prune": true,
	"remote.prunetags": true, "remote.push": true, "remote.pushdefault": true, "remote.pushurl": true,
	"remote.skipdefaultupdate": true, "remote.skipfetchall": true, "remote.tagopt": true, "remote.url": true,
	"url.insteadof": true, "url.pushinsteadof": true,
	"user.email": true, "user.name": true, "user.signingkey": true,
}

// ownedOptions hold over every configuration.
var ownedOptions = slices.Concat(hooksOff, []string{
	"-c", "gc.auto=0", "-c", "maintenance.auto=false", "-c", "tag.gpgSign=false", "-c", "protocol.ext.allow=never",
})

// owned makes a command run with the configuration of the user and the
// harmless part of that of the repository, without any hook.
func (protection *protection) owned(ctx context.Context, directory string, arguments []string) (invocation, error) {
	arguments = slices.Concat(ownedOptions, arguments)
	if !linksFiles {
		return overrideHooks(ctx, directory, arguments)
	}
	return protection.configurations.use(ctx, directory, arguments, forWriting)
}

// branchSection holds what git remembers of each branch.
const branchSection = "branch"

// frozenConfiguration is a configuration one command has to itself: what is
// checked there is what git reads, and git may write to it.
type frozenConfiguration struct {
	directory string
	layout    repositoryLayout
	shared    string
	// settings are those of the repository, kept or not.
	settings []setting
	branches map[string][]setting
}

// freeze copies the configuration a command in a folder is to use.
func (protection *protection) freeze(ctx context.Context, directory string, layout repositoryLayout) (*frozenConfiguration, error) {
	settings, err := readSettings(ctx, directory)
	if err != nil {
		return nil, err
	}
	folder := protection.configurations.folder
	if err := os.MkdirAll(folder, privateDirectoryMode); err != nil {
		return nil, err
	}
	shared, err := os.MkdirTemp(folder, "once-")
	if err != nil {
		return nil, err
	}
	frozen := &frozenConfiguration{directory: directory, layout: layout, shared: shared, settings: ofRepository(settings)}
	if err := frozen.fill(ctx); err != nil {
		frozen.discard()
		return nil, err
	}
	return frozen, nil
}

func (frozen *frozenConfiguration) fill(ctx context.Context) error {
	resolved, err := filepath.EvalSymlinks(frozen.shared)
	if err != nil {
		return err
	}
	frozen.shared = resolved
	if err := linkShared(frozen.shared, frozen.layout.commonDirectory); err != nil {
		return err
	}
	if err := replaceFile(frozen.file(), writeConfiguration(frozen.settings, forWriting.keeps, frozen.layout.worktree == "")); err != nil {
		return err
	}
	frozen.branches, err = frozen.branchSettings(ctx)
	return err
}

func (frozen *frozenConfiguration) discard() { _ = os.RemoveAll(frozen.shared) }

func (frozen *frozenConfiguration) file() string {
	return filepath.Join(frozen.shared, configurationName)
}

func (frozen *frozenConfiguration) execute(ctx context.Context, arguments ...string) (string, error) {
	return execute(ctx, frozen.directory, nil, frozen.layout.standIn(frozen.shared, slices.Concat(ownedOptions, arguments), nil))
}

// carry brings to the repository what a command wrote: the settings of its
// branches, and the branch the main checkout is on.
func (frozen *frozenConfiguration) carry(ctx context.Context) error {
	after, err := frozen.branchSettings(ctx)
	if err != nil {
		return err
	}
	if err := carryBranches(ctx, frozen.directory, frozen.branches, after); err != nil {
		return err
	}
	return carryHead(frozen.shared, frozen.layout.commonDirectory)
}

// change runs a command that may write to the configuration, as git branch
// does, once the configuration it is to use was accepted.
func (protection *protection) change(ctx context.Context, directory string, arguments []string, accept func(frozen *frozenConfiguration) error) (string, error) {
	layout, found := locateRepository(directory)
	if !linksFiles || !found {
		prepared, err := protection.owned(ctx, directory, arguments)
		if err != nil {
			return "", err
		}
		return execute(ctx, directory, nil, prepared)
	}
	frozen, err := protection.freeze(ctx, directory, layout)
	if err != nil {
		return "", err
	}
	defer frozen.discard()
	if accept != nil {
		if err := accept(frozen); err != nil {
			return "", err
		}
	}
	output, err := frozen.execute(ctx, arguments...)
	if err != nil {
		return output, err
	}
	return output, frozen.carry(ctx)
}

// branchSettings lists the settings of each branch.
func (frozen *frozenConfiguration) branchSettings(ctx context.Context) (map[string][]setting, error) {
	output, err := execute(ctx, frozen.directory, nil, invocation{arguments: []string{"config", "--file", frozen.file(), "--list", "-z"}})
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

// carryBranches makes the same changes in the configuration of the repository,
// one setting at a time: what was left out of the copy stays. git config runs
// nothing.
func carryBranches(ctx context.Context, directory string, before map[string][]setting, after map[string][]setting) error {
	change := func(arguments ...string) error {
		_, err := execute(ctx, directory, nil, invocation{arguments: append([]string{"config", "--local"}, arguments...)})
		return err
	}
	for branch, settings := range before {
		if slices.Equal(settings, after[branch]) {
			continue
		}
		for _, each := range settings {
			if !slices.ContainsFunc(after[branch], func(other setting) bool { return other.name == each.name }) {
				// Missing already when another git removed it meanwhile.
				_ = change("--unset-all", each.name)
			}
		}
	}
	for branch, settings := range after {
		if slices.Equal(settings, before[branch]) {
			continue
		}
		for index, each := range settings {
			first := !slices.ContainsFunc(settings[:index], func(other setting) bool { return other.name == each.name })
			arguments := []string{"--add", each.name, each.value}
			if first {
				arguments = []string{"--replace-all", each.name, each.value}
			}
			if err := change(arguments...); err != nil {
				return err
			}
		}
	}
	return nil
}

// carryHead moves to the repository the branch the main checkout is on, when a
// new name made git write it: git replaces the link rather than what it leads
// to.
func carryHead(shared string, commonDirectory string) error {
	head := filepath.Join(shared, "HEAD")
	information, err := os.Lstat(head)
	if err != nil || information.Mode()&os.ModeSymlink != 0 {
		return err
	}
	content, err := os.ReadFile(head)
	if err != nil {
		return err
	}
	return replaceFile(filepath.Join(commonDirectory, "HEAD"), content)
}
