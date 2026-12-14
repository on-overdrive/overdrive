package reviews

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// sonarProjectFiles are the files that may name the Sonar project of a
// repository, each with the pattern reading the key out of it.
var sonarProjectFiles = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"sonar-project.properties", regexp.MustCompile(`(?m)^\s*sonar\.projectKey\s*[=:]\s*(\S+)\s*$`)},
	{".sonarcloud.properties", regexp.MustCompile(`(?m)^\s*sonar\.projectKey\s*[=:]\s*(\S+)\s*$`)},
	{"build.gradle", regexp.MustCompile(`sonar\.projectKey["']\s*,\s*["']([^"']+)["']`)},
	{"build.gradle.kts", regexp.MustCompile(`sonar\.projectKey["']\s*,\s*["']([^"']+)["']`)},
	{"pom.xml", regexp.MustCompile(`<sonar\.projectKey>\s*([^<\s]+)\s*</sonar\.projectKey>`)},
	{"package.json", regexp.MustCompile(`"sonar\.projectKey"\s*:\s*"([^"]+)"`)},
}

// detectSonarProject reads the key of the Sonar project in the build files
// at the root of a folder, or gives empty.
func detectSonarProject(folder string) string {
	if folder == "" {
		return ""
	}
	for _, file := range sonarProjectFiles {
		content, err := os.ReadFile(filepath.Join(folder, file.name))
		if err != nil {
			continue
		}
		if match := file.pattern.FindSubmatch(content); match != nil {
			return strings.TrimSpace(string(match[1]))
		}
	}
	return ""
}
