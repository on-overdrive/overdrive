package app

import (
	"os"
	"path/filepath"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/onboarding"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// onboardingProjects adds the folders the welcome offers.
type onboardingProjects struct {
	projects   *projects.Service
	repository *projects.Repository
	tasks      *tasks.Repository
}

func (source onboardingProjects) Paths() ([]string, error) {
	list, err := source.repository.List()
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(list))
	for _, project := range list {
		paths = append(paths, project.Path)
	}
	return paths, nil
}

// Add registers the folder; its main workspace is made as the project is
// announced.
func (source onboardingProjects) Add(path string) (string, string, error) {
	project, err := source.projects.Add(path)
	if err != nil {
		return "", "", err
	}
	main, found, err := source.tasks.MainOf(project.ID)
	if err != nil || !found {
		return project.ID, "", err
	}
	return project.ID, main.ID, nil
}

// onboardingSessions records the sessions found in the history of the
// first agent of a workspace, which resumes them.
type onboardingSessions struct {
	repository *sessions.Repository
}

func (sink onboardingSessions) Import(taskID string, providerIdentifier string, providerSessionIdentifier string, startedAt time.Time, endedAt time.Time) (bool, error) {
	return sink.repository.Import(domain.AgentSession{
		ID:                        domain.NewIdentifier(),
		TaskID:                    taskID,
		TerminalID:                domain.AgentTerminalID(taskID),
		ProviderIdentifier:        providerIdentifier,
		ProviderSessionIdentifier: providerSessionIdentifier,
		StartedAt:                 startedAt,
		EndedAt:                   &endedAt,
	})
}

// onboardingPlaces are the folders never offered as projects: temporary
// folders and those of applications.
func onboardingPlaces() onboarding.Places {
	home, _ := os.UserHomeDir()
	excluded := []string{
		os.TempDir(), "/tmp", "/private/tmp", "/var/folders", "/private/var/folders",
		// Folders of applications, not of projects.
		filepath.Join(home, "Library"), filepath.Join(home, "AppData"), filepath.Join(home, ".config"),
	}
	if resolved, err := filepath.EvalSymlinks(os.TempDir()); err == nil {
		excluded = append(excluded, resolved)
	}
	return onboarding.Places{Home: home, Excluded: excluded}
}

// sessionSources read where Claude Code, Codex and OpenCode keep their
// sessions.
func sessionSources() []onboarding.Source {
	home, _ := os.UserHomeDir()
	codexHome := os.Getenv("CODEX_HOME")
	if codexHome == "" {
		codexHome = filepath.Join(home, ".codex")
	}
	return []onboarding.Source{
		onboarding.ClaudeCodeSessions(claudecode.ProjectsDirectory()),
		onboarding.CodexSessions(filepath.Join(codexHome, "sessions")),
		onboarding.OpenCodeSessions(openCodeDatabasePath()),
	}
}

// openCodeDatabasePath is the database OpenCode keeps its sessions in.
func openCodeDatabasePath() string {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, _ := os.UserHomeDir()
		dataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataHome, "opencode", "opencode.db")
}
