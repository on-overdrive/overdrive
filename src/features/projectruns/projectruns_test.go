package projectruns

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestDetect(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  Suggestion
	}{
		{"nothing recognised", map[string]string{"README.md": "hello"}, Suggestion{}},
		{"Spring Boot with the Maven wrapper", map[string]string{"pom.xml": "<artifactId>spring-boot-starter-web</artifactId>", "mvnw": ""}, Suggestion{"./mvnw spring-boot:run", "Spring Boot (Maven)"}},
		{"Spring Boot with Maven", map[string]string{"pom.xml": "spring-boot"}, Suggestion{"mvn spring-boot:run", "Spring Boot (Maven)"}},
		{"Spring Boot with the Gradle wrapper", map[string]string{"build.gradle.kts": `id("org.springframework.boot")`, "gradlew": ""}, Suggestion{"./gradlew bootRun", "Spring Boot (Gradle)"}},
		{"Node.js with a dev script", map[string]string{"package.json": `{"scripts":{"start":"node .","dev":"vite"}}`}, Suggestion{"npm run dev", "Node.js"}},
		{"Node.js with pnpm", map[string]string{"package.json": `{"scripts":{"start":"node ."}}`, "pnpm-lock.yaml": ""}, Suggestion{"pnpm run start", "Node.js"}},
		{"Node.js without scripts", map[string]string{"package.json": `{}`, "yarn.lock": ""}, Suggestion{"yarn start", "Node.js"}},
		{"Go", map[string]string{"go.mod": "module example"}, Suggestion{"go run .", "Go"}},
		{"Rust", map[string]string{"Cargo.toml": ""}, Suggestion{"cargo run", "Rust"}},
		{"Django", map[string]string{"manage.py": ""}, Suggestion{"python manage.py runserver", "Django"}},
		{"Docker Compose", map[string]string{"compose.yaml": ""}, Suggestion{"docker compose up", "Docker Compose"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			directory := t.TempDir()
			for name, content := range testCase.files {
				if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := Detect(directory); got != testCase.want {
				t.Errorf("Detect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

type fixedProjects struct{ directory string }

func (projects fixedProjects) Directory(string) (string, error) { return projects.directory, nil }

type fakeInterpreters struct{}

func (fakeInterpreters) Command(interpreter string, name string, content string) ([]string, error) {
	return []string{interpreter, name}, nil
}

type recordingTerminals struct{ started []Terminal }

func (terminals *recordingTerminals) StartRun(terminal Terminal) error {
	terminals.started = append(terminals.started, terminal)
	return nil
}

func TestConfigurationSuggestsFromTheRepository(t *testing.T) {
	repository := t.TempDir()
	if err := os.WriteFile(filepath.Join(repository, "go.mod"), []byte("module example"), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewService(memorySettings{}, fixedProjects{repository}, fakeInterpreters{}, &recordingTerminals{})
	configuration, err := service.Configuration("project", "")
	if err != nil {
		t.Fatal(err)
	}
	if configuration.Command != "" || configuration.Suggestion.Command != "go run ." {
		t.Errorf("Configuration() = %+v", configuration)
	}
}

func TestRunRefusesAProjectWithoutCommand(t *testing.T) {
	terminals := &recordingTerminals{}
	service := NewService(memorySettings{}, fixedProjects{}, fakeInterpreters{}, terminals)
	if err := service.Run(RunRequest{ProjectID: "project", WorkspaceDirectory: t.TempDir()}); err == nil {
		t.Fatal("Run() started a project without a command")
	}
	if len(terminals.started) != 0 {
		t.Errorf("a terminal started: %+v", terminals.started)
	}
}

func TestRunStartsTheSavedCommand(t *testing.T) {
	workspace := t.TempDir()
	cases := []struct {
		name        string
		interpreter string
		want        func(command []string) bool
	}{
		{"default shell", "", func(command []string) bool {
			return command[len(command)-1] == "npm run dev" && (runtime.GOOS == "windows" || command[1] == "-l")
		}},
		{"chosen interpreter", "bash", func(command []string) bool {
			return reflect.DeepEqual(command, []string{"bash", "run-project"})
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			terminals := &recordingTerminals{}
			service := NewService(memorySettings{}, fixedProjects{}, fakeInterpreters{}, terminals)
			if err := service.Save(Configuration{ProjectID: "project", Command: " npm run dev ", Interpreter: testCase.interpreter}); err != nil {
				t.Fatal(err)
			}
			if err := service.Run(RunRequest{ProjectID: "project", TaskID: "task", TerminalID: "terminal", WorkspaceDirectory: workspace}); err != nil {
				t.Fatal(err)
			}
			started := terminals.started[0]
			if started.WorkingDirectory != workspace || started.TaskID != "task" || !testCase.want(started.Command) {
				t.Errorf("started %+v", started)
			}
		})
	}
}
