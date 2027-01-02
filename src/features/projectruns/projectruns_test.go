package projectruns

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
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

type fixedProjects struct {
	directory string
	sandboxed bool
}

func (projects fixedProjects) Directory(string) (string, error) { return projects.directory, nil }
func (projects fixedProjects) Sandboxed(string) (bool, error)   { return projects.sandboxed, nil }

type fakeInterpreters struct{}

func (fakeInterpreters) Command(_ string, interpreter string, name string, content string) ([]string, error) {
	return []string{interpreter, name}, nil
}

type recordingTerminals struct {
	started []Terminal
	written []string
	running map[string]bool
	outputs map[string]Output
	// ended, when set, is told of the running terminals closed, as their
	// process ends.
	ended func(terminalID string)
}

func (terminals *recordingTerminals) Close(terminalID string) error {
	if terminals.running[terminalID] && terminals.ended != nil {
		go terminals.ended(terminalID)
	}
	delete(terminals.running, terminalID)
	return nil
}

func (terminals *recordingTerminals) Output(terminalID string) (Output, error) {
	output, found := terminals.outputs[terminalID]
	if !found {
		return Output{}, failures.New(failures.KindNotFound, "no terminal")
	}
	return output, nil
}

func (terminals *recordingTerminals) StartRun(terminal Terminal) error {
	terminals.started = append(terminals.started, terminal)
	if terminals.running == nil {
		terminals.running = map[string]bool{}
	}
	terminals.running[terminal.TerminalID] = true
	return nil
}

func (terminals *recordingTerminals) Write(terminalID string, data string) error {
	terminals.written = append(terminals.written, terminalID+":"+data)
	return nil
}

type recordingFailures struct {
	published []domain.ScriptFailedEvent
	changes   []domain.ProjectRunChangedEvent
	addresses []domain.ProjectRunAddressesEvent
}

func (failures *recordingFailures) PublishRunAddresses(addresses domain.ProjectRunAddressesEvent) {
	failures.addresses = append(failures.addresses, addresses)
}

func (failures *recordingFailures) PublishRunChange(change domain.ProjectRunChangedEvent) {
	failures.changes = append(failures.changes, change)
}

func (failures *recordingFailures) PublishScriptFailure(failure domain.ScriptFailedEvent) {
	failures.published = append(failures.published, failure)
}

func TestConfigurationSuggestsFromTheRepository(t *testing.T) {
	repository := t.TempDir()
	if err := os.WriteFile(filepath.Join(repository, "go.mod"), []byte("module example"), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewService(memorySettings{}, fixedProjects{directory: repository}, fakeInterpreters{}, &recordingTerminals{}, &recordingFailures{})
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
	service := NewService(memorySettings{}, fixedProjects{}, fakeInterpreters{}, terminals, &recordingFailures{})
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
			service := NewService(memorySettings{}, fixedProjects{}, fakeInterpreters{}, terminals, &recordingFailures{})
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

func TestObserveExitReportsOnlyTheRunsThatFailed(t *testing.T) {
	cases := []struct {
		name     string
		stop     bool
		exitCode int
		want     bool
	}{
		{"error", false, 1, true},
		{"success", false, 0, false},
		{"closed by the application", false, killedExitCode, false},
		{"interrupted", false, interruptedExitCode, false},
		{"stopped by the user", true, 1, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			failures := &recordingFailures{}
			terminals := &recordingTerminals{}
			service := NewService(memorySettings{}, fixedProjects{}, fakeInterpreters{}, terminals, failures)
			if err := service.Save(Configuration{ProjectID: "project", Command: "npm run dev"}); err != nil {
				t.Fatal(err)
			}
			if err := service.Run(RunRequest{ProjectID: "project", TaskID: "task", TerminalID: "terminal", WorkspaceDirectory: t.TempDir()}); err != nil {
				t.Fatal(err)
			}
			if testCase.stop {
				if err := service.Stop("terminal"); err != nil {
					t.Fatal(err)
				}
			}
			service.ObserveExit("terminal", "task", testCase.exitCode)
			service.ObserveExit("other terminal", "task", 1)
			if reported := len(failures.published) == 1; reported != testCase.want {
				t.Fatalf("failures = %+v, want reported %v", failures.published, testCase.want)
			}
			if testCase.want && (failures.published[0].TaskID != "task" || failures.published[0].ExitCode != testCase.exitCode) {
				t.Errorf("failure = %+v", failures.published[0])
			}
		})
	}
}
