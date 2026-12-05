package projectruns

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// detector recognises a kind of project from its files.
type detector struct {
	framework string
	// matches returns the command running the project, or false.
	matches func(directory string) (string, bool)
}

// detectors are tried in order: the most specific first.
var detectors = []detector{
	{framework: "Spring Boot (Maven)", matches: func(directory string) (string, bool) {
		if !fileContains(directory, "pom.xml", "spring-boot") {
			return "", false
		}
		return withWrapper(directory, "mvnw", "mvn") + " spring-boot:run", true
	}},
	{framework: "Spring Boot (Gradle)", matches: func(directory string) (string, bool) {
		if !fileContains(directory, "build.gradle", "org.springframework.boot") &&
			!fileContains(directory, "build.gradle.kts", "org.springframework.boot") {
			return "", false
		}
		return withWrapper(directory, "gradlew", "gradle") + " bootRun", true
	}},
	{framework: "Node.js", matches: nodeCommand},
	{framework: "Go", matches: func(directory string) (string, bool) {
		return "go run .", exists(directory, "go.mod")
	}},
	{framework: "Rust", matches: func(directory string) (string, bool) {
		return "cargo run", exists(directory, "Cargo.toml")
	}},
	{framework: "Django", matches: func(directory string) (string, bool) {
		return "python manage.py runserver", exists(directory, "manage.py")
	}},
	{framework: "Ruby on Rails", matches: func(directory string) (string, bool) {
		return "bin/rails server", exists(directory, filepath.Join("bin", "rails"))
	}},
	{framework: "Docker Compose", matches: func(directory string) (string, bool) {
		for _, name := range []string{"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"} {
			if exists(directory, name) {
				return "docker compose up", true
			}
		}
		return "", false
	}},
}

// nodeScripts are the package.json scripts that run a project, preferred in
// this order.
var nodeScripts = []string{"dev", "start", "serve"}

// nodeLockFiles tell the package manager of a Node.js project.
var nodeLockFiles = []struct{ file, manager string }{
	{"pnpm-lock.yaml", "pnpm"},
	{"yarn.lock", "yarn"},
	{"bun.lock", "bun"},
	{"bun.lockb", "bun"},
}

// Detect guesses the command that runs the project in the directory.
func Detect(directory string) Suggestion {
	if directory == "" {
		return Suggestion{}
	}
	for _, candidate := range detectors {
		if command, found := candidate.matches(directory); found {
			return Suggestion{Command: command, Framework: candidate.framework}
		}
	}
	return Suggestion{}
}

func nodeCommand(directory string) (string, bool) {
	content, err := os.ReadFile(filepath.Join(directory, "package.json"))
	if err != nil {
		return "", false
	}
	var manifest struct {
		Scripts map[string]string `json:"scripts"`
	}
	// A package.json that does not parse still says it is a Node.js project.
	_ = json.Unmarshal(content, &manifest)
	manager := "npm"
	for _, lock := range nodeLockFiles {
		if exists(directory, lock.file) {
			manager = lock.manager
			break
		}
	}
	for _, script := range nodeScripts {
		if _, defined := manifest.Scripts[script]; defined {
			return manager + " run " + script, true
		}
	}
	return manager + " start", true
}

// withWrapper prefers the wrapper script the project ships, such as mvnw.
func withWrapper(directory string, wrapper string, tool string) string {
	if exists(directory, wrapper) {
		return "./" + wrapper
	}
	return tool
}

func exists(directory string, name string) bool {
	_, err := os.Stat(filepath.Join(directory, name))
	return err == nil
}

func fileContains(directory string, name string, text string) bool {
	content, err := os.ReadFile(filepath.Join(directory, name))
	return err == nil && strings.Contains(string(content), text)
}
