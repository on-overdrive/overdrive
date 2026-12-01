package reviews

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// jenkins talks to a Jenkins server with a user and an API token.
type jenkins struct {
	client  *http.Client
	siteURL string
	user    string
	token   string
}

const lastBuildFields = "number,result,building,url"

func (server jenkins) authorization() string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(server.user+":"+server.token))
}

func (server jenkins) call(method string, address string, headers map[string]string, target any) error {
	return call(server.client, apiRequest{
		service:       "Jenkins",
		method:        method,
		address:       address,
		authorization: server.authorization(),
		headers:       headers,
	}, target)
}

func (server jenkins) account() (string, error) {
	var user struct {
		FullName string `json:"fullName"`
		ID       string `json:"id"`
	}
	if err := server.call(http.MethodGet, server.siteURL+"/me/api/json", nil, &user); err != nil {
		return "", err
	}
	if user.FullName != "" {
		return user.FullName, nil
	}
	return user.ID, nil
}

// jenkinsJobMarker precedes each folder and job name in a Jenkins address.
const jenkinsJobMarker = "job"

// jobSegments reads the folder and job names of a job given as "team/api",
// as copied from an address, "team/job/api" or "/job/team/job/api", or as
// the whole address of the job.
func jobSegments(job string) []string {
	if address, err := url.Parse(job); err == nil && address.Host != "" {
		// What comes before the first marker is the server, or a view.
		path := address.EscapedPath()
		if position := strings.Index(path, "/"+jenkinsJobMarker+"/"); position >= 0 {
			path = path[position:]
		}
		if unescaped, err := url.PathUnescape(path); err == nil {
			job = unescaped
		}
	}
	parts := strings.FieldsFunc(job, func(character rune) bool { return character == '/' })
	segments := []string{}
	for position := 0; position < len(parts); position++ {
		// The name after a marker is kept, even when it is "job" itself.
		if parts[position] == jenkinsJobMarker && position+1 < len(parts) {
			position++
		}
		segments = append(segments, parts[position])
	}
	return segments
}

// jobURL is the address of a job, and of its branch in a multibranch
// pipeline, where a "/" of the branch is encoded twice.
func (server jenkins) jobURL(job string, branch string) string {
	address := server.siteURL
	for _, segment := range jobSegments(job) {
		address += "/job/" + url.PathEscape(segment)
	}
	if branch != "" {
		address += "/job/" + url.PathEscape(strings.ReplaceAll(branch, "/", "%2F"))
	}
	return address
}

// jenkinsBuild is a build as the Jenkins API describes it.
type jenkinsBuild struct {
	Number   int    `json:"number"`
	Result   string `json:"result"`
	Building bool   `json:"building"`
	URL      string `json:"url"`
}

// lastBuildOf reads the last build of the job at an address, or of its
// branch job.
func (server jenkins) lastBuildOf(address string) (*jenkinsBuild, error) {
	var last jenkinsBuild
	if err := server.call(http.MethodGet, address+"/lastBuild/api/json?tree="+lastBuildFields, nil, &last); err != nil {
		return nil, err
	}
	return &last, nil
}

// listedBranchBuild reads the last build of a branch from the list of its
// multibranch pipeline. A branch such as feature/x has "%252F" in its own
// address, which some servers and proxies redirect forever.
func (server jenkins) listedBranchBuild(job string, branch string) (*jenkinsBuild, error) {
	var pipeline struct {
		Jobs []struct {
			Name      string        `json:"name"`
			LastBuild *jenkinsBuild `json:"lastBuild"`
		} `json:"jobs"`
	}
	address := server.jobURL(job, "") + "/api/json?tree=jobs[name,lastBuild[" + lastBuildFields + "]]"
	if err := server.call(http.MethodGet, address, nil, &pipeline); err != nil {
		return nil, err
	}
	for _, branchJob := range pipeline.Jobs {
		// Jenkins names the branch job "feature%2Fx".
		if name, err := url.PathUnescape(branchJob.Name); err == nil && name == branch {
			return branchJob.LastBuild, nil
		}
	}
	return nil, errNotFoundResponse
}

// pullRequestJob names the job a multibranch pipeline builds for an open pull
// request: while it is open, the branch job no longer builds and may be gone.
func pullRequestJob(number int) string {
	return "PR-" + strconv.Itoa(number)
}

// build is the last build of the open pull request of the branch, else of
// the branch job of a multibranch pipeline, or of the job itself when it has
// no branches. pullRequest is 0 without an open pull request.
func (server jenkins) build(job string, branch string, pullRequest int) (*Build, error) {
	if pullRequest > 0 {
		last, err := server.lastBuildOf(server.jobURL(job, pullRequestJob(pullRequest)))
		if err == nil {
			return describeBuild(job, last, true), nil
		}
		if err != errNotFoundResponse {
			return nil, err
		}
	}
	branchJob := server.jobURL(job, branch)
	var last *jenkinsBuild
	var err error
	if strings.Contains(branch, "/") {
		last, err = server.listedBranchBuild(job, branch)
	} else {
		last, err = server.lastBuildOf(branchJob)
	}
	restartable := true
	if err == errNotFoundResponse {
		restartable = false
		last, err = server.lastBuildOf(server.jobURL(job, ""))
	}
	if err != nil && err != errNotFoundResponse {
		return nil, err
	}
	if last == nil {
		return &Build{Provider: ProviderJenkins, Name: "Jenkins " + job, Status: BuildNone, Summary: "never built", URL: branchJob, CanRestart: true}, nil
	}
	return describeBuild(job, last, restartable), nil
}

func describeBuild(job string, last *jenkinsBuild, restartable bool) *Build {
	status := jenkinsStatus(last.Building, last.Result)
	return &Build{
		Provider:   ProviderJenkins,
		Name:       "Jenkins " + job,
		Status:     status,
		Summary:    fmt.Sprintf("#%d %s", last.Number, status),
		URL:        last.URL,
		CanRestart: restartable,
	}
}

// trigger starts the job of the open pull request of the branch, else the
// branch job. pullRequest is 0 without an open pull request.
func (server jenkins) trigger(job string, branch string, pullRequest int) error {
	if pullRequest > 0 {
		err := server.triggerAt(server.jobURL(job, pullRequestJob(pullRequest)) + "/build")
		if err != errNotFoundResponse {
			return err
		}
	}
	return server.triggerAt(server.jobURL(job, branch) + "/build")
}

// triggerAt starts a job, with a crumb when the server asks for one.
func (server jenkins) triggerAt(address string) error {
	err := server.call(http.MethodPost, address, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "denied") {
		return err
	}
	var crumb struct {
		Crumb             string `json:"crumb"`
		CrumbRequestField string `json:"crumbRequestField"`
	}
	if crumbError := server.call(http.MethodGet, server.siteURL+"/crumbIssuer/api/json", nil, &crumb); crumbError != nil {
		return err
	}
	return server.call(http.MethodPost, address, map[string]string{crumb.CrumbRequestField: crumb.Crumb}, nil)
}

func jenkinsStatus(building bool, result string) string {
	if building {
		return BuildRunning
	}
	switch result {
	case "SUCCESS":
		return BuildPassing
	case "FAILURE":
		return BuildFailing
	case "UNSTABLE":
		return BuildUnstable
	case "ABORTED":
		return BuildAborted
	default:
		return BuildPending
	}
}
