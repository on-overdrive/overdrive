package gitcommand

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// networkCommands reach a remote with the credentials of the user, which a
// sandbox hides: they run outside, and nothing of the repository with them.
var networkCommands = []string{"fetch", "ls-remote", "push"}

// recursingCommands go on with the submodules, each with its configuration.
var recursingCommands = []string{"fetch", "push"}

const leaveSubmodules = "--no-recurse-submodules"

// wayToRemote are the settings that tell how to reach a remote, by naming a
// program or where a password goes. An agent may have set them: those that are
// not plainly safe are refused rather than left out, since reaching the remote
// another way could use the wrong account.
var wayToRemote = map[string]bool{
	"core.askpass": true, "core.gitproxy": true, "core.sshcommand": true, "credential.helper": true,
	"remote.proxy": true, "remote.receivepack": true, "remote.uploadpack": true, "remote.vcs": true,
}

var (
	// plainSSH only chooses the key, the port or the version of the protocol.
	plainSSH = regexp.MustCompile(`^ssh( -[46]| -p ?\d+| -o ?IdentitiesOnly=(yes|no)| -i ?([\w./~@+-]+|"[^"$` + "`" + `\\]+"|'[^']+'))*$`)
	// plainHelper is one of those installed along with git.
	plainHelper = regexp.MustCompile(`^[a-z][a-z0-9-]*$|^$`)
	// remoteAddress has a scheme, or a host before a path.
	remoteAddress = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.-]*://|[^/\\:]{2,}:)`)
)

func isTrustedWay(setting setting) bool {
	switch setting.kind() {
	case "core.sshcommand":
		return plainSSH.MatchString(setting.value)
	case "credential.helper":
		return plainHelper.MatchString(setting.value)
	default:
		return false
	}
}

func isUntrustedWay(setting setting) bool {
	section, _, _ := setting.nameParts()
	return (wayToRemote[setting.kind()] || strings.EqualFold(section, "http")) && !forWriting(setting)
}

// reach runs a command that reaches a remote, in a repository of Overdrive.
func (protection *protection) reach(ctx context.Context, runner *Runner, arguments []string, position int) (string, error) {
	command := arguments[position]
	if slices.Contains(recursingCommands, command) {
		arguments = slices.Insert(slices.Clone(arguments), position+1, leaveSubmodules)
	}
	own, err := protection.openOwn(ctx, runner)
	if err != nil {
		return "", err
	}
	defer own.discard()
	if err := checkWay(own.settings); err != nil {
		return "", err
	}
	if err := own.checkRemotes(ctx); err != nil {
		return "", err
	}
	if command == "push" {
		// Told afterwards, a sandbox that does not start would leave the remote
		// changed.
		if err := protection.trySandbox(ctx, runner); err != nil {
			return "", err
		}
		if !runner.hookless {
			if err := own.checkPush(ctx, arguments, position); err != nil {
				return "", err
			}
		}
	}
	output, err := own.git(ctx, nil, nil, arguments...)
	// What one reference refuses, the others may have done.
	carried := own.carry(ctx, command)
	if carried != nil && err == nil {
		carried = fmt.Errorf("the %s was done, but the repository could not note it: %w", command, carried)
	}
	return output, errors.Join(err, carried)
}

// checkWay refuses what an agent may have set up on the way to a remote.
func checkWay(settings []setting) error {
	for _, each := range settings {
		if isUntrustedWay(each) {
			return failures.New(failures.KindDenied, "this repository sets "+each.name+", which an agent in a sandbox could have changed: "+
				"set it in your own configuration of git instead, with git config --global")
		}
	}
	return nil
}

// checkRemotes refuses a remote an agent may write to. The addresses are those
// git reaches, once the settings that replace some are applied.
func (own *ownRepository) checkRemotes(ctx context.Context) error {
	output, err := own.git(ctx, nil, nil, "remote", "--verbose")
	if err != nil {
		return err
	}
	for line := range strings.Lines(output) {
		name, address, _ := strings.Cut(strings.TrimSpace(line), "\t")
		// What follows tells fetches from pushes.
		if end := strings.LastIndex(address, " ("); end >= 0 {
			address = address[:end]
		}
		if path := localPath(own.directory, address); path != "" && own.protection.exposes(path) {
			return failures.New(failures.KindDenied, "the remote "+name+" is in "+path+", where an agent in a sandbox could have left hooks")
		}
	}
	return nil
}

// localPath is the folder of a remote on this computer, empty for another one.
func localPath(directory string, address string) string {
	if parsed, err := url.Parse(address); err == nil && strings.EqualFold(parsed.Scheme, "file") {
		return filepath.FromSlash(parsed.Path)
	}
	if address == "" || remoteAddress.MatchString(address) {
		return ""
	}
	return absoluteFrom(directory, address)
}
