package reviews

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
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

// jobURL is the address of a job such as "team/api", and of its branch in a
// multibranch pipeline, where a "/" of the branch is encoded twice.
func (server jenkins) jobURL(job string, branch string) string {
	address := server.siteURL
	for _, segment := range strings.Split(strings.Trim(job, "/"), "/") {
		if segment != "" {
			address += "/job/" + url.PathEscape(segment)
		}
	}
	if branch != "" {
		address += "/job/" + url.PathEscape(strings.ReplaceAll(branch, "/", "%2F"))
	}
	return address
}

// build is the last build of the branch job of a multibranch pipeline, or of
// the job itself when it has no branches.
func (server jenkins) build(job string, branch string) (*Build, error) {
	var last struct {
		Number   int    `json:"number"`
		Result   string `json:"result"`
		Building bool   `json:"building"`
		URL      string `json:"url"`
	}
	branchJob := server.jobURL(job, branch)
	err := server.call(http.MethodGet, branchJob+"/lastBuild/api/json?tree="+lastBuildFields, nil, &last)
	restartable := true
	if err == errNotFoundResponse {
		restartable = false
		err = server.call(http.MethodGet, server.jobURL(job, "")+"/lastBuild/api/json?tree="+lastBuildFields, nil, &last)
	}
	if err == errNotFoundResponse {
		return &Build{Provider: ProviderJenkins, Name: "Jenkins " + job, Status: BuildNone, Summary: "never built", URL: branchJob, CanRestart: true}, nil
	}
	if err != nil {
		return nil, err
	}
	status := jenkinsStatus(last.Building, last.Result)
	return &Build{
		Provider:   ProviderJenkins,
		Name:       "Jenkins " + job,
		Status:     status,
		Summary:    fmt.Sprintf("#%d %s", last.Number, status),
		URL:        last.URL,
		CanRestart: restartable,
	}, nil
}

// trigger starts the branch job, with a crumb when the server asks for one.
func (server jenkins) trigger(job string, branch string) error {
	address := server.jobURL(job, branch) + "/build"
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
