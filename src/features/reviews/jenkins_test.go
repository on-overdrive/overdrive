package reviews

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJenkinsJobURL(t *testing.T) {
	server := jenkins{siteURL: "https://jenkins.acme.com"}
	const want = "https://jenkins.acme.com/job/team/job/api/job/develop"
	for _, job := range []string{
		"team/api",
		"team/job/api",
		"/job/team/job/api/",
		"https://jenkins.acme.com/job/team/job/api/",
		"https://jenkins.acme.com/view/all/job/team/job/api",
	} {
		if got := server.jobURL(job, "develop"); got != want {
			t.Errorf("jobURL(%q) = %s; want %s", job, got, want)
		}
	}

	// A job may itself be named "job".
	if got, want := server.jobURL("team/job", ""), "https://jenkins.acme.com/job/team/job/job"; got != want {
		t.Errorf("jobURL of a job named job = %s; want %s", got, want)
	}
	if got, want := server.jobURL("https://jenkins.acme.com/job/my%20team/job/api", "feat/x"), "https://jenkins.acme.com/job/my%20team/job/api/job/feat%252Fx"; got != want {
		t.Errorf("jobURL of an encoded address = %s; want %s", got, want)
	}
}

func TestMatchesTheJobOfARepository(t *testing.T) {
	jobs := []string{"acme/api", "legacy/api", "tools/web-site", "billing", "billing-old"}
	for _, test := range []struct {
		owner, name, want string
	}{
		{"acme", "api", "acme/api"},                // the folder of the owner settles it
		{"other", "api", ""},                       // two jobs named api, none in other
		{"acme", "billing", "billing"},             // a job at the root
		{"acme", "Web_Site.git", "tools/web-site"}, // loose names match
		{"acme", "unknown", ""},
	} {
		if got := matchJob(jobs, Repository{Owner: test.owner, Name: test.name}); got != test.want {
			t.Errorf("matchJob(%s/%s) = %q; want %q", test.owner, test.name, got, test.want)
		}
	}
}

func TestDetectsTheServerOfTheEnvironment(t *testing.T) {
	environment := map[string]string{"JENKINS_URL": "jenkins.acme.com/", "JENKINS_USER_ID": "ada", "JENKINS_API_TOKEN": "secret"}
	detection := detectJenkins(func(name string) string { return environment[name] })
	if detection != (JenkinsDetection{SiteURL: "https://jenkins.acme.com", User: "ada", HasToken: true}) {
		t.Fatalf("detection = %+v", detection)
	}
	if detection := detectJenkins(func(string) string { return "" }); detection.SiteURL != "" {
		t.Fatalf("detection without variables = %+v", detection)
	}
}

func TestBuildsAndStartsThePullRequestJobOfABranch(t *testing.T) {
	var triggered string
	site := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case request.URL.EscapedPath() == "/job/team/job/api/job/PR-199/lastBuild/api/json":
			writeJSON(writer, map[string]any{"number": 4, "result": "SUCCESS", "url": "pr-199-4"})
		case request.Method == http.MethodPost && strings.HasSuffix(request.URL.EscapedPath(), "/build"):
			triggered = request.URL.EscapedPath()
			writer.WriteHeader(http.StatusCreated)
		case strings.Contains(request.URL.EscapedPath(), "%252F"):
			// The branch job of an open pull request redirects forever.
			http.Redirect(writer, request, request.URL.EscapedPath(), http.StatusFound)
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(site.Close)
	server := jenkins{client: site.Client(), siteURL: site.URL}

	build, err := server.build("team/api", "feature/YELLOW-5016", 199)
	if err != nil {
		t.Fatal(err)
	}
	if build.URL != "pr-199-4" || build.Summary != "#4 passing" || !build.CanRestart {
		t.Fatalf("build = %+v", build)
	}
	if err := server.trigger("team/api", "feature/YELLOW-5016", 199); err != nil {
		t.Fatal(err)
	}
	if triggered != "/job/team/job/api/job/PR-199/build" {
		t.Fatalf("triggered %q", triggered)
	}
}

func TestOnlyAnOpenPullRequestHasItsJob(t *testing.T) {
	for _, test := range []struct {
		pull *PullRequest
		want int
	}{
		{nil, 0},
		{&PullRequest{Number: 199, State: PullRequestOpen}, 199},
		{&PullRequest{Number: 199, State: PullRequestDraft}, 199},
		{&PullRequest{Number: 199, State: PullRequestMerged}, 0},
	} {
		if got := openPullRequestNumber(test.pull); got != test.want {
			t.Errorf("openPullRequestNumber(%+v) = %d; want %d", test.pull, got, test.want)
		}
	}
}
