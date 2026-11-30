package reviews

import "testing"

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
