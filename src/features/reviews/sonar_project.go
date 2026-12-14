package reviews

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

// sonarSkippedFolders hold dependencies or build output, never the Sonar
// project of the repository.
var sonarSkippedFolders = []string{"node_modules", "build", "dist", "target", "vendor", "bin", "out"}

// sonarProject is the Sonar project a repository names, and the folder,
// from the root of the repository, Sonar reads its files from.
type sonarProject struct {
	key string
	// folder is empty when the build files are at the root, such as "app"
	// when they are in app/; Sonar's paths start from there.
	folder string
}

// detectSonarProject reads the key of the Sonar project in the build files
// at the root of a folder, else in those of its folders one level down, such
// as app/. It gives an empty project when none names one.
func detectSonarProject(root string) sonarProject {
	if root == "" {
		return sonarProject{}
	}
	if key := sonarKeyIn(root); key != "" {
		return sonarProject{key: key}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return sonarProject{}
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") || slices.Contains(sonarSkippedFolders, name) {
			continue
		}
		if key := sonarKeyIn(filepath.Join(root, name)); key != "" {
			return sonarProject{key: key, folder: name}
		}
	}
	return sonarProject{}
}

// sonarKeyIn reads the key the build files of one folder name, or empty.
func sonarKeyIn(folder string) string {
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
