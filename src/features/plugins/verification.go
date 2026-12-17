package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// officialHost and officialOwner are where the plugins of Overdrive live.
const (
	officialHost  = "github.com"
	officialOwner = "on-overdrive"
)

// verifiedCommitsSettingKey holds the commit of each plugin that the official
// repository was seen to hold. The address in a plugin folder proves nothing
// alone: a folder copied by hand can claim any.
const verifiedCommitsSettingKey = "plugins.verifiedCommits"

// isOfficialRepository tells whether an address is a repository of the
// organization of Overdrive, over HTTPS or SSH.
func isOfficialRepository(address string) bool {
	address = strings.TrimSpace(address)
	if path, found := strings.CutPrefix(address, "git@"+officialHost+":"); found {
		address = "ssh://git@" + officialHost + "/" + path
	}
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "ssh") || !strings.EqualFold(parsed.Host, officialHost) {
		return false
	}
	owner, repository, _ := strings.Cut(strings.Trim(parsed.Path, "/"), "/")
	return strings.EqualFold(owner, officialOwner) && repository != "" && !strings.Contains(repository, "/")
}

// recordVerification notes the commit of a plugin just installed or updated
// when its official repository has it at the tip of a branch or a tag. A
// repository that cannot be asked leaves the plugin unverified.
func (service *Service) recordVerification(identifier string, directory string) {
	source := sourceOf(directory)
	if !service.official(source) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitOperationTimeout)
	defer cancel()
	commit, err := gitcommand.NewRunner(directory).Run(ctx, "rev-parse", "HEAD")
	if err != nil {
		slog.Warn("reading the commit of a plugin", "plugin", identifier, "error", err)
		return
	}
	commit = strings.TrimSpace(commit)
	// Asked from outside the plugin folder, whose git settings could answer
	// for another repository.
	references, err := gitcommand.NewRunner(service.directory).Run(ctx, "ls-remote", "--heads", "--tags", "--", source)
	if err != nil {
		slog.Warn("verifying a plugin", "plugin", identifier, "error", err)
		return
	}
	for _, line := range strings.Split(references, "\n") {
		if hash, _, _ := strings.Cut(line, "\t"); hash == commit {
			if err := service.saveVerifiedCommit(identifier, commit); err != nil {
				slog.Warn("saving the verification of a plugin", "plugin", identifier, "error", err)
			}
			return
		}
	}
}

// saveVerifiedCommit notes the verified commit of a plugin; empty forgets it.
func (service *Service) saveVerifiedCommit(identifier string, commit string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	commits, err := service.verifiedCommits()
	if err != nil {
		return err
	}
	if commit == "" {
		delete(commits, identifier)
	} else {
		commits[identifier] = commit
	}
	encoded, err := json.Marshal(commits)
	if err != nil {
		return fmt.Errorf("encoding the verified plugins: %w", err)
	}
	if err := service.settings.Set(verifiedCommitsSettingKey, string(encoded)); err != nil {
		return fmt.Errorf("saving the verified plugins: %w", err)
	}
	return nil
}

func (service *Service) verifiedCommits() (map[string]string, error) {
	commits := map[string]string{}
	value, found, err := service.settings.Get(verifiedCommitsSettingKey)
	if err != nil {
		return nil, fmt.Errorf("reading the verified plugins: %w", err)
	}
	if !found {
		return commits, nil
	}
	if err := json.Unmarshal([]byte(value), &commits); err != nil {
		return nil, fmt.Errorf("parsing the verified plugins: %w", err)
	}
	return commits, nil
}

// isVerified tells whether a plugin folder still holds exactly the commit its
// official repository was seen to have, with no file changed since.
func (service *Service) isVerified(directory string, source string, commit string) bool {
	if commit == "" || !service.official(source) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), sourceLookupTimeout)
	defer cancel()
	runner := gitcommand.NewRunner(directory)
	head, err := runner.Run(ctx, "rev-parse", "HEAD")
	if err != nil || strings.TrimSpace(head) != commit {
		return false
	}
	changes, err := runner.Run(ctx, "status", "--porcelain", "--untracked-files=all")
	return err == nil && strings.TrimSpace(changes) == ""
}
