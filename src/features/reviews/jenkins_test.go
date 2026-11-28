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
