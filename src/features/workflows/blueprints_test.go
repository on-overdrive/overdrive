package workflows

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func newBlueprintService(t *testing.T) (*BlueprintService, *Service) {
	t.Helper()
	service, _ := newTestService(t)
	return NewBlueprintService(service.repository, memorySettings{}, filepath.Join(t.TempDir(), "blueprints")), service
}

func TestAnExportedWorkflowReadsBackWithoutItsIdentifier(t *testing.T) {
	blueprints, service := newBlueprintService(t)
	workflow := sample()
	workflow.Icon = "bug"
	workflow.Links[0].Condition = "tests > 0 & green"
	workflow.Stages[0].Instruction = "Send it to @Review"
	workflow.Stages[0].Agent = AgentChoice{ProviderIdentifier: "claude-code", Model: "opus", Effort: "high", Mode: "plan"}
	workflow.Input = &Input{Source: InputLinear, X: 30, Y: -140}
	saved, err := service.Save(workflow)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "simple.json")
	if err := blueprints.Export(saved.ID, path); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(path)
	if strings.Contains(string(content), saved.ID) || !strings.Contains(string(content), "tests > 0 & green") {
		t.Fatalf("content = %s", content)
	}
	read, err := blueprints.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if read.ID != "" || read.Name != "Simple" || read.Icon != "bug" ||
		!reflect.DeepEqual(read.Stages, saved.Stages) || !reflect.DeepEqual(read.Links, saved.Links) || !reflect.DeepEqual(read.Input, workflow.Input) {
		t.Fatalf("read = %+v, want %+v", read, saved)
	}
}

func TestDecodeBlueprintRefusesOtherFiles(t *testing.T) {
	cases := map[string]struct{ content, want string }{
		"another JSON file": {`{"name": "package"}`, "not a workflow"},
		"not JSON":          {`name: x`, "not a workflow"},
		"a newer format":    {`{"overdriveWorkflow": 99, "name": "x"}`, "newer version"},
		"a wrong type":      {`{"overdriveWorkflow": 1, "name": 3}`, "cannot be read"},
		"no stage":          {`{"overdriveWorkflow": 1, "name": "x"}`, "at least one stage"},
		"a link to nowhere": {
			`{"overdriveWorkflow": 1, "name": "x", "stages": [{"id": "a", "name": "A", "owner": "agent", "entry": "manual"}], "links": [{"fromStageId": "a", "toStageId": "b"}]}`,
			"a link goes",
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeBlueprint([]byte(testCase.content)); err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("decodeBlueprint() error = %v, want %q", err, testCase.want)
			}
		})
	}
}

func TestAConnectedRepositoryOffersItsWorkflows(t *testing.T) {
	blueprints, _ := newBlueprintService(t)
	source := gittest.NewRepository(t)
	commit := func(path string, content string) {
		gittest.WriteFile(t, source, path, content)
		gittest.Run(t, source, "add", "-A")
		gittest.Run(t, source, "commit", "-m", path)
	}
	named := func(name string) string {
		workflow := sample()
		workflow.Name = name
		content, err := encodeBlueprint(workflow)
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	commit("team/release.json", named("Release"))
	commit("package.json", `{"name": "other"}`)
	commit("broken.json", `{"overdriveWorkflow": 1, "name": "x"}`)

	connected, err := blueprints.Connect(" " + source + " ")
	if err != nil {
		t.Fatal(err)
	}
	if len(connected.Workflows) != 1 || connected.Workflows[0].Name != "Release" {
		t.Fatalf("workflows = %+v", connected.Workflows)
	}
	if len(connected.Problems) != 1 || !strings.HasPrefix(connected.Problems[0], "broken.json: ") {
		t.Fatalf("problems = %v", connected.Problems)
	}
	if _, err := blueprints.Connect(source); err == nil {
		t.Fatal("a repository connects twice")
	}

	// A history written again is followed too.
	gittest.WriteFile(t, source, "team/release.json", named("Release 2"))
	gittest.Run(t, source, "commit", "-a", "--amend", "-m", "again")
	refreshed, err := blueprints.Refresh(source)
	if err != nil || len(refreshed.Workflows) != 1 || refreshed.Workflows[0].Name != "Release 2" {
		t.Fatalf("refreshed = %+v, %v", refreshed, err)
	}

	if err := blueprints.Disconnect(source); err != nil {
		t.Fatal(err)
	}
	listed, err := blueprints.Repositories()
	if err != nil || len(listed) != 0 {
		t.Fatalf("listed = %+v, %v", listed, err)
	}
	if _, err := os.Stat(blueprints.copyOf(source)); !os.IsNotExist(err) {
		t.Fatalf("the copy stays: %v", err)
	}
}

func TestARepositoryThatCannotBeReadIsNotConnected(t *testing.T) {
	blueprints, _ := newBlueprintService(t)
	for _, url := range []string{"", "--upload-pack=x", filepath.Join(t.TempDir(), "missing")} {
		if _, err := blueprints.Connect(url); err == nil {
			t.Fatalf("%q connects", url)
		}
	}
	if listed, err := blueprints.Repositories(); err != nil || len(listed) != 0 {
		t.Fatalf("listed = %+v, %v", listed, err)
	}
}

func TestABlueprintWithGuardsIsRefusedByOlderVersions(t *testing.T) {
	for name, testCase := range map[string]struct {
		change func(*Stage)
		format string
	}{
		"nothing":        {func(*Stage) {}, `"overdriveWorkflow": 1`},
		"checks":         {func(stage *Stage) { stage.Checks = true }, `"overdriveWorkflow": 2`},
		"a conversation": {func(stage *Stage) { stage.FreshSession = true }, `"overdriveWorkflow": 2`},
		"a base":         {func(stage *Stage) { stage.LatestBase = true }, `"overdriveWorkflow": 3`},
		"a limit":        {func(stage *Stage) { stage.MaximumRounds = 3 }, `"overdriveWorkflow": 2`},
	} {
		workflow := sample()
		testCase.change(&workflow.Stages[0])
		content, err := encodeBlueprint(workflow)
		if err != nil || !strings.Contains(string(content), testCase.format) {
			t.Fatalf("%s: content = %s, %v", name, content, err)
		}
		read, err := decodeBlueprint(content)
		if err != nil || read.Stages[0] != workflow.Stages[0] {
			t.Fatalf("%s: read = %+v, %v", name, read, err)
		}
	}
}
