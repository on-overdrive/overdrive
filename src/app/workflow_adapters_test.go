package app

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/settings"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

func TestAgentsGetTheToolsOfTheStagesOnlyWithTheFactory(t *testing.T) {
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	preferences := settings.NewRepository(connection)
	servers := withoutStages(overdriveMCPServers("/opt/overdrive"), preferences)
	leftOut := func() string { return servers("task", []string{"app_run"})[0].Environment[cli.LeftOutToolsVariable] }
	if got := leftOut(); got != "app_run,"+strings.Join(cli.StageTools(), ",") {
		t.Errorf("left out %q while the factory is off", got)
	}
	if err := preferences.Set("experimental.factory", "true"); err != nil {
		t.Fatal(err)
	}
	if got := leftOut(); got != "app_run" {
		t.Errorf("left out %q while the factory is on", got)
	}
	if len(overdriveTools{settings: preferences}.List()) != len(cli.MCPTools()) {
		t.Error("the settings do not list every tool")
	}
}
