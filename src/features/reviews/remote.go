package reviews

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const originRemote = "origin"

// scpLikeRemote matches git@host:owner/name.git.
var scpLikeRemote = regexp.MustCompile(`^[\w.-]+@([\w.-]+):(.+)$`)

// remoteRepository reads the origin remote of a worktree.
func remoteRepository(ctx context.Context, worktreePath string) (Repository, error) {
	output, err := gitcommand.NewRunner(worktreePath).Run(ctx, "remote", "get-url", originRemote)
	if err != nil {
		return Repository{}, failures.New(failures.KindNotFound, "the repository has no origin remote")
	}
	return parseRemote(strings.TrimSpace(output))
}

// parseRemote reads the host, owner and name of a remote URL: HTTPS, SSH
// or the scp-like git@host:owner/name form.
func parseRemote(remote string) (Repository, error) {
	var host, path string
	if match := scpLikeRemote.FindStringSubmatch(remote); match != nil && !strings.Contains(remote, "://") {
		host, path = match[1], match[2]
	} else {
		parsed, err := url.Parse(remote)
		if err != nil || parsed.Host == "" {
			return Repository{}, failures.New(failures.KindInvalidInput, "cannot read the remote "+remote)
		}
		host, path = parsed.Hostname(), parsed.Path
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	slash := strings.LastIndex(path, "/")
	if slash <= 0 {
		return Repository{}, failures.New(failures.KindInvalidInput, "cannot read the repository of "+remote)
	}
	repository := Repository{Host: strings.ToLower(host), Owner: path[:slash], Name: path[slash+1:]}
	repository.URL = "https://" + repository.Host + "/" + repository.Owner + "/" + repository.Name
	return repository, nil
}
