package reviews

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSonarGateStatus(t *testing.T) {
	for _, test := range []struct {
		status                  string
		failed                  int
		wantStatus, wantSummary string
	}{
		{"OK", 0, BuildPassing, "Quality gate passed"},
		{"WARN", 0, BuildUnstable, "Quality gate passed with warnings"},
		{"ERROR", 1, BuildFailing, "1 condition failed"},
		{"ERROR", 3, BuildFailing, "3 conditions failed"},
		{"ERROR", 0, BuildFailing, "Quality gate failed"},
		{"NONE", 0, BuildNone, ""},
	} {
		status, summary := sonarGateStatus(test.status, test.failed)
		if status != test.wantStatus || summary != test.wantSummary {
			t.Errorf("sonarGateStatus(%s, %d) = %s, %q; want %s, %q", test.status, test.failed, status, summary, test.wantStatus, test.wantSummary)
		}
	}
}

func TestReadsTheQualityGateOfAPullRequest(t *testing.T) {
	wantAuthorization := "Basic " + base64.StdEncoding.EncodeToString([]byte("secret:"))
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != wantAuthorization {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		query := request.URL.Query()
		if request.URL.Path != "/api/qualitygates/project_status" || query.Get("projectKey") != "acme_api" || query.Get("pullRequest") != "42" || query.Has("branch") {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = writer.Write([]byte(`{"projectStatus":{"status":"ERROR","conditions":[{"status":"ERROR"},{"status":"OK"},{"status":"ERROR"}]}}`))
	}))
	defer server.Close()

	client := sonar{client: server.Client(), siteURL: server.URL, token: "secret"}
	gate, err := client.gate(sonarTarget{projectKey: "acme_api", branch: "feat/x", pullRequest: 42})
	if err != nil {
		t.Fatal(err)
	}
	want := Build{
		Provider: ProviderSonar,
		Name:     sonarGateName,
		Status:   BuildFailing,
		Summary:  "2 conditions failed",
		URL:      server.URL + "/dashboard?id=acme_api&pullRequest=42",
	}
	if gate == nil || *gate != want {
		t.Fatalf("gate = %+v; want %+v", gate, want)
	}

	// A branch never analysed says so, without a problem.
	gate, err = client.gate(sonarTarget{projectKey: "acme_api", branch: "feat/y"})
	if err != nil || gate == nil || gate.Status != BuildNone || gate.Summary != "no analysis of this branch yet" {
		t.Fatalf("gate of a branch never analysed = %+v, %v", gate, err)
	}
}

func TestReadsTheIssuesOfABranch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		query := request.URL.Query()
		if request.URL.Path != "/api/issues/search" || query.Get("branch") != "feat/x" || query.Get("inNewCodePeriod") != "true" || query.Get("resolved") != "false" {
			writer.WriteHeader(http.StatusBadRequest)
			_, _ = writer.Write([]byte(`{"errors":[{"msg":"unexpected query"}]}`))
			return
		}
		_, _ = writer.Write([]byte(`{
			"total": 3,
			"issues": [
				{"key":"A1","rule":"go:S1192","severity":"MAJOR","component":"acme_api:src/main.go","line":12,"message":"Define a constant","type":"CODE_SMELL"},
				{"key":"A2","rule":"go:S2068","severity":"BLOCKER","component":"acme_api:src/secret.go","message":"Remove this password","type":"VULNERABILITY"},
				{"key":"A3","rule":"common:S1","severity":"INFO","component":"acme_api","message":"On the project","type":"BUG"}
			],
			"components": [{"key":"acme_api:src/main.go","path":"src/main.go"}]
		}`))
	}))
	defer server.Close()

	client := sonar{client: server.Client(), siteURL: server.URL, token: "secret"}
	issues, err := client.issues(sonarTarget{projectKey: "acme_api", branch: "feat/x"})
	if err != nil {
		t.Fatal(err)
	}
	if issues.Total != 3 || len(issues.Issues) != 3 {
		t.Fatalf("issues = %+v", issues)
	}
	for index, want := range []SonarIssue{
		{Key: "A1", Path: "src/main.go", Line: 12, Type: SonarIssueCodeSmell, Severity: "MAJOR", Message: "Define a constant", Rule: "go:S1192"},
		{Key: "A2", Path: "src/secret.go", Type: SonarIssueVulnerability, Severity: "BLOCKER", Message: "Remove this password", Rule: "go:S2068"},
		{Key: "A3", Path: "", Type: SonarIssueBug, Severity: "INFO", Message: "On the project", Rule: "common:S1"},
	} {
		got := issues.Issues[index]
		want.URL = server.URL + "/project/issues?branch=feat%2Fx&id=acme_api&open=" + want.Key
		if got != want {
			t.Errorf("issue %d = %+v; want %+v", index, got, want)
		}
	}

	// Sonar's own error messages are shown.
	_, err = client.issues(sonarTarget{projectKey: "acme_api", pullRequest: 7})
	if err == nil || readableMessage(err) != "Sonar answered 400 Bad Request: unexpected query" {
		t.Fatalf("error = %v", err)
	}
}

func TestDetectsTheSonarProjectOfAFolder(t *testing.T) {
	for _, test := range []struct {
		file, content, want string
	}{
		{"sonar-project.properties", "sonar.organization=acme\nsonar.projectKey = acme_api\n", "acme_api"},
		{"build.gradle", "sonar {\n  properties {\n    property 'sonar.projectKey', 'acme_gradle'\n  }\n}", "acme_gradle"},
		{"build.gradle.kts", `sonar { properties { property("sonar.projectKey", "acme_kotlin") } }`, "acme_kotlin"},
		{"pom.xml", "<properties>\n  <sonar.projectKey>acme:maven</sonar.projectKey>\n</properties>", "acme:maven"},
		{"package.json", `{"name":"web","sonar.projectKey":"acme_web"}`, "acme_web"},
		{"build.gradle", "plugins { id 'java' }", ""},
	} {
		folder := t.TempDir()
		if err := os.WriteFile(filepath.Join(folder, test.file), []byte(test.content), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := detectSonarProject(folder); got != (sonarProject{key: test.want}) {
			t.Errorf("detectSonarProject with %s = %+v; want %q", test.file, got, test.want)
		}
	}
	if got := detectSonarProject(""); got != (sonarProject{}) {
		t.Errorf("detectSonarProject without a folder = %+v", got)
	}
}

func TestDetectsTheSonarProjectOfAFolderOneLevelDown(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{
		"node_modules/lib/sonar-project.properties": "sonar.projectKey=wrong",
		"app/sonar-project.properties":              "sonar.projectKey=fr.asys.c3:c3-core-core-api-java\nsonar.sources=src\n",
		"test/build.gradle":                         "plugins { id 'java' }",
	} {
		file := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := sonarProject{key: "fr.asys.c3:c3-core-core-api-java", folder: "app"}
	if got := detectSonarProject(root); got != want {
		t.Fatalf("detectSonarProject = %+v; want %+v", got, want)
	}

	// The paths Sonar gives start from that folder.
	target := sonarTarget{folder: "app"}
	if got := target.repositoryPath("src/main/Api.java"); got != "app/src/main/Api.java" {
		t.Errorf("repositoryPath = %q", got)
	}
	if got := target.repositoryPath(""); got != "" {
		t.Errorf("repositoryPath of the whole project = %q", got)
	}
}

func TestTellsWhenAQualityGateTurns(t *testing.T) {
	watch := newBuildFinishWatch()
	gate := func(status string) []Build {
		return []Build{{Provider: ProviderSonar, Name: sonarGateName, Status: status}}
	}
	if finished := watch.observe("task", "feat/x", gate(BuildPassing)); len(finished) != 0 {
		t.Fatalf("first reading = %+v; want nothing", finished)
	}
	if finished := watch.observe("task", "feat/x", gate(BuildPassing)); len(finished) != 0 {
		t.Fatalf("same gate = %+v; want nothing", finished)
	}
	finished := watch.observe("task", "feat/x", gate(BuildFailing))
	if len(finished) != 1 || finished[0].Provider != ProviderSonar || finished[0].Status != BuildFailing {
		t.Fatalf("gate that failed = %+v", finished)
	}
	if finished := watch.observe("task", "feat/x", gate(BuildPassing)); len(finished) != 1 || finished[0].Status != BuildPassing {
		t.Fatalf("gate that recovered = %+v", finished)
	}

	// Builds of other services only count once they were seen running.
	jenkins := func(status string) []Build {
		return []Build{{Provider: ProviderJenkins, Name: "api", Status: status}}
	}
	watch.observe("task", "feat/x", jenkins(BuildPassing))
	if finished := watch.observe("task", "feat/x", jenkins(BuildFailing)); len(finished) != 0 {
		t.Fatalf("Jenkins build not seen running = %+v; want nothing", finished)
	}
}

func TestAConnectedSonarAlwaysShowsOnTheReview(t *testing.T) {
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		asked = append(asked, request.URL.Query().Get("projectKey"))
		writer.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	settings, secrets := newMemoryStore(), newMemoryStore()
	service := newTestService(settings, secrets, projects{"project"}, nil)
	if err := service.Save(ConnectionRequest{Service: ProviderSonar, SiteURL: server.URL, Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()

	review, err := service.Review(ReviewRequest{ProjectID: "project", WorktreePath: workspace, Branch: "feature"})
	if err != nil || len(review.Builds) != 1 || review.Builds[0] != sonarWithoutProject() {
		t.Fatalf("review without a Sonar project = %+v, %v", review, err)
	}

	if err := os.MkdirAll(filepath.Join(workspace, "app"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "app", "sonar-project.properties"), []byte("sonar.projectKey=acme_api\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	review, err = service.Review(ReviewRequest{ProjectID: "project", WorktreePath: workspace, Branch: "feature"})
	if err != nil || len(review.Builds) != 1 || review.Builds[0].Status != BuildNone || review.Builds[0].Summary != "no analysis of this branch yet" {
		t.Fatalf("review of a branch never analysed = %+v, %v", review, err)
	}
	if len(asked) != 1 || asked[0] != "acme_api" {
		t.Fatalf("asked Sonar for %v", asked)
	}

	// Without Sonar connected, nothing of it shows.
	if err := service.Disconnect(ProviderSonar); err != nil {
		t.Fatal(err)
	}
	if review, _ := service.Review(ReviewRequest{ProjectID: "project", WorktreePath: workspace, Branch: "feature"}); len(review.Builds) != 0 {
		t.Fatalf("review without Sonar = %+v", review.Builds)
	}
}
