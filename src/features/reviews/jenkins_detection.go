package reviews

import (
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"
)

// jenkinsJobListLifetime is how long the jobs of the server are kept before
// they are listed again, so detection costs one request every few minutes.
const jenkinsJobListLifetime = 5 * time.Minute

// jenkinsJobFields lists the jobs four folders deep, with their class to tell
// a folder from a job.
const jenkinsJobFields = "jobs[_class,name,jobs[_class,name,jobs[_class,name,jobs[_class,name]]]]"

// Variables the Jenkins command line tools read, where a server is detected.
const (
	jenkinsURLVariable   = "JENKINS_URL"
	jenkinsUserVariable  = "JENKINS_USER_ID"
	jenkinsTokenVariable = "JENKINS_API_TOKEN"
)

// jenkinsNode is a folder or a job as the Jenkins API lists them.
type jenkinsNode struct {
	Class string        `json:"_class"`
	Name  string        `json:"name"`
	Jobs  []jenkinsNode `json:"jobs"`
}

// isFolder tells a folder, or an organization folder, whose children are
// jobs; the branches of a multibranch pipeline are not.
func (node jenkinsNode) isFolder() bool {
	return strings.HasSuffix(node.Class, "Folder")
}

// jobPaths lists every job of the server, as "team/api".
func (server jenkins) jobPaths() ([]string, error) {
	var root jenkinsNode
	if err := server.call(http.MethodGet, server.siteURL+"/api/json?tree="+jenkinsJobFields, nil, &root); err != nil {
		return nil, err
	}
	paths := []string{}
	var walk func(nodes []jenkinsNode, prefix string)
	walk = func(nodes []jenkinsNode, prefix string) {
		for _, node := range nodes {
			if node.isFolder() {
				walk(node.Jobs, prefix+node.Name+"/")
			} else {
				paths = append(paths, prefix+node.Name)
			}
		}
	}
	walk(root.Jobs, "")
	return paths, nil
}

// jenkinsJobList keeps the jobs of the server for a few minutes. A failure is
// kept as long, so an unreachable server is not asked at every review.
type jenkinsJobList struct {
	mutex   sync.Mutex
	siteURL string
	paths   []string
	readAt  time.Time
}

func (list *jenkinsJobList) read(server jenkins) []string {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	if list.siteURL == server.siteURL && time.Since(list.readAt) < jenkinsJobListLifetime {
		return list.paths
	}
	paths, err := server.jobPaths()
	if err != nil {
		paths = nil
	}
	list.siteURL, list.paths, list.readAt = server.siteURL, paths, time.Now()
	return paths
}

func (list *jenkinsJobList) forget() {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	list.readAt = time.Time{}
}

// Levels of likeness between a job and a repository.
const (
	unlike = iota
	sameLooseName
	sameName
	sameOwnerAndName
)

// matchJob finds the job that builds a repository: the one named like it,
// in a folder named like its owner when several are. Without a single best
// job, it finds none rather than a wrong one.
func matchJob(paths []string, repository Repository) string {
	name := strings.TrimSuffix(strings.ToLower(repository.Name), ".git")
	if name == "" {
		return ""
	}
	owner := strings.ToLower(repository.Owner)
	best, bestLevel, ties := "", unlike, 0
	for _, path := range paths {
		segments := strings.Split(strings.ToLower(path), "/")
		last := segments[len(segments)-1]
		level := unlike
		switch {
		case last == name && len(segments) > 1 && segments[len(segments)-2] == owner:
			level = sameOwnerAndName
		case last == name:
			level = sameName
		case looseName(last) == looseName(name):
			level = sameLooseName
		}
		switch {
		case level > bestLevel:
			best, bestLevel, ties = path, level, 1
		case level == bestLevel && level != unlike:
			ties++
		}
	}
	if ties != 1 {
		return ""
	}
	return best
}

// looseName keeps the letters and digits of a name, so "my-api" is "my_api".
func looseName(name string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			return character
		}
		return -1
	}, name)
}

// JenkinsDetection is a server found in the environment, through the
// variables of the Jenkins command line tools.
type JenkinsDetection struct {
	SiteURL  string `json:"siteUrl"`
	User     string `json:"user"`
	HasToken bool   `json:"hasToken"`
}

// detectJenkins reads the server of the environment, or nothing.
func detectJenkins(environment func(string) string) JenkinsDetection {
	siteURL, err := normalizeSiteURL(environment(jenkinsURLVariable))
	if strings.TrimSpace(environment(jenkinsURLVariable)) == "" || err != nil {
		return JenkinsDetection{}
	}
	return JenkinsDetection{
		SiteURL:  siteURL,
		User:     strings.TrimSpace(environment(jenkinsUserVariable)),
		HasToken: strings.TrimSpace(environment(jenkinsTokenVariable)) != "",
	}
}

// detectedJenkinsRequest is the connection of the server of the environment.
func detectedJenkinsRequest(environment func(string) string) ConnectionRequest {
	detection := detectJenkins(environment)
	return ConnectionRequest{
		Service: ProviderJenkins,
		SiteURL: detection.SiteURL,
		User:    detection.User,
		Token:   strings.TrimSpace(environment(jenkinsTokenVariable)),
	}
}
