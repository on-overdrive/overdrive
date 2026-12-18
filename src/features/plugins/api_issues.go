package plugins

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Issue is an issue of the tracker, as plugins read it.
type Issue struct {
	Key     string       `json:"key"`
	Summary string       `json:"summary"`
	Type    string       `json:"type"`
	Status  string       `json:"status"`
	URL     string       `json:"url"`
	Parent  *IssueParent `json:"parent"`
}

// IssueParent is the issue another one belongs to, such as its epic.
type IssueParent struct {
	Key     string `json:"key"`
	Summary string `json:"summary"`
	Type    string `json:"type"`
}

// IssueReader reads the issues of the tracker the user connected.
type IssueReader interface {
	Issue(key string) (Issue, error)
}

type issueKey struct {
	Key string `json:"key"`
}

func getIssue(_ context.Context, service *Service, _ loadedPlugin, raw json.RawMessage) (any, error) {
	parameters, err := decodeParameters[issueKey](raw)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(parameters.Key) == "" {
		return nil, failures.New(failures.KindInvalidInput, "an issue needs a key")
	}
	if service.workspace.Issues == nil {
		return nil, failures.New(failures.KindNotFound, "issues are not available")
	}
	return service.workspace.Issues.Issue(parameters.Key)
}
