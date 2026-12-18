package plugins

import (
	"encoding/json"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type fakeIssues map[string]Issue

func (issues fakeIssues) Issue(key string) (Issue, error) {
	issue, found := issues[key]
	if !found {
		return Issue{}, failures.New(failures.KindNotFound, "issue "+key+" not found")
	}
	return issue, nil
}

func TestAPluginReadsAnIssueAndItsParent(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "timesheet", map[string]string{
		ManifestFileName: `{"apiVersion":2,"identifier":"timesheet","name":"Timesheet","main":"main.js","permissions":["issues.read"]}`,
		"main.js":        `overdrive.ready();`,
	})
	issues := fakeIssues{"WEB-42": {Key: "WEB-42", Summary: "Migrate", Parent: &IssueParent{Key: "WEB-7", Summary: "Checkout redesign", Type: "Epic"}}}
	sinks := &recordingSinks{themes: map[string][]domain.Theme{}, agents: map[string][]domain.CustomAgentDefinition{}, profiles: map[string][]domain.ContextProfile{}}
	service := NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, memorySettings{permissionsSettingKey: `{}`}, discarding(), Workspace{Issues: issues})
	service.Reload()
	if _, err := service.SetPermissions("timesheet", map[Permission]Access{PermissionBackground: AccessAllow, PermissionIssuesRead: AccessDeny}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Call("timesheet", "issues.get", `{"key":"WEB-42"}`); !failures.Is(err, failures.KindDenied) {
		t.Fatalf("a denied plugin read an issue: %v", err)
	}
	if _, err := service.SetPermissions("timesheet", map[Permission]Access{PermissionIssuesRead: AccessAllow}); err != nil {
		t.Fatal(err)
	}
	result, err := service.Call("timesheet", "issues.get", `{"key":"WEB-42"}`)
	var issue Issue
	if err != nil || json.Unmarshal([]byte(result), &issue) != nil || issue.Parent == nil || issue.Parent.Key != "WEB-7" {
		t.Fatalf("issues.get = %s, %v", result, err)
	}
	if _, err := service.Call("timesheet", "issues.get", `{"key":"WEB-1"}`); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("an unknown issue = %v", err)
	}
}
