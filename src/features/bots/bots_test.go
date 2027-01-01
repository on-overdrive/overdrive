package bots

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

type fakeProjects struct {
	added   map[string]domain.Project
	removed []string
}

func (projects *fakeProjects) AddHidden(path string) (domain.Project, error) {
	if project, found := projects.added[path]; found {
		return project, nil
	}
	project := domain.Project{ID: "project-" + filepath.Base(path), Path: path, Hidden: true}
	projects.added[path] = project
	return project, nil
}

func (projects *fakeProjects) Remove(projectID string) error {
	projects.removed = append(projects.removed, projectID)
	return nil
}

type fakeWorkspaces struct {
	titles  map[string]string
	started []AgentStart
	running map[string]bool
	busy    map[string]bool
	// onStop records the end of the session of a stopped agent.
	onStop func(terminalID string)
}

func (workspaces *fakeWorkspaces) Ensure(projectID string, title string) (domain.Task, error) {
	workspaces.titles[projectID] = title
	return domain.Task{ID: "task-" + projectID, ProjectID: projectID, Title: title}, nil
}

func (workspaces *fakeWorkspaces) StartAgent(request AgentStart) error {
	workspaces.started = append(workspaces.started, request)
	workspaces.running[request.TerminalID] = true
	return nil
}

func (workspaces *fakeWorkspaces) Stop(terminalID string) error {
	workspaces.running[terminalID] = false
	if workspaces.onStop != nil {
		workspaces.onStop(terminalID)
	}
	return nil
}

func (workspaces *fakeWorkspaces) Busy(_ string, terminalID string) bool {
	return workspaces.busy[terminalID]
}

func (workspaces *fakeWorkspaces) Running(terminalID string) bool {
	return workspaces.running[terminalID]
}

type fakeSessions struct {
	sessions []domain.AgentSession
	deleted  chan string
}

func (sessions *fakeSessions) List(string) ([]domain.AgentSession, error) {
	return sessions.sessions, nil
}

func (sessions *fakeSessions) Delete(sessionID string) error {
	sessions.sessions = slices.DeleteFunc(sessions.sessions, func(session domain.AgentSession) bool { return session.ID == sessionID })
	if sessions.deleted != nil {
		sessions.deleted <- sessionID
	}
	return nil
}

type fakeSchedules struct {
	deleted []string
}

func (schedules *fakeSchedules) Delete(scheduleID string) error {
	if slices.Contains(schedules.deleted, scheduleID) {
		return os.ErrNotExist
	}
	schedules.deleted = append(schedules.deleted, scheduleID)
	return nil
}

type fakeTrust struct {
	folders []string
}

func (trust *fakeTrust) Trust(_ string, folder string) error {
	trust.folders = append(trust.folders, folder)
	return nil
}

type fakePrompts struct{}

func (fakePrompts) FirstPrompt(string, string) string { return "Check the backups\nevery night" }

type fakeSettings map[string]string

func (settings fakeSettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings fakeSettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

// testSchedules records the scheduled tasks the bots of a test removed.
var testSchedules = &fakeSchedules{}

func newTestService(t *testing.T) (*Service, *fakeProjects, *fakeWorkspaces, *fakeSessions) {
	t.Helper()
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	projects := &fakeProjects{added: map[string]domain.Project{}}
	workspaces := &fakeWorkspaces{titles: map[string]string{}, running: map[string]bool{}, busy: map[string]bool{}}
	sessions := &fakeSessions{}
	return NewService(directory, projects, workspaces, sessions, &fakeTrust{}, testSchedules, fakeSettings{enabledSettingKey: "true"}, fakePrompts{}, nil, nil), projects, workspaces, sessions
}

func TestCreateWritesTheFolderAndRegistersIt(t *testing.T) {
	service, _, workspaces, _ := newTestService(t)
	bot, err := service.Create(Draft{
		Name: " Atlas ", ProviderIdentifier: "claude-code",
		Avatar: Avatar{Shape: "drop", Eyes: "visor", Color: "teal", Motion: "dance", Temperament: "grumpy", Held: "mug"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if bot.Name != "Atlas" || bot.ProjectID == "" || bot.TaskID == "" || workspaces.titles[bot.ProjectID] != "Atlas" {
		t.Fatalf("bot = %+v", bot)
	}
	soul, err := service.Soul(bot.ID)
	if err != nil || !strings.HasPrefix(soul, "You are grumpy.") || strings.Contains(soul, "<!--") {
		t.Fatalf("soul = %q, %v", soul, err)
	}
	if _, err := os.Stat(filepath.Join(bot.Folder, memoryDirectoryName)); err != nil {
		t.Fatalf("memory folder: %v", err)
	}
	listed, err := service.List()
	if err != nil || len(listed) != 1 || listed[0].Avatar.Eyes != "visor" || listed[0].Avatar.Motion != "dance" || listed[0].Avatar.Held != "mug" || listed[0].TaskID != bot.TaskID {
		t.Fatalf("listed = %+v, %v", listed, err)
	}
	if _, err := service.Create(Draft{Name: "atlas", ProviderIdentifier: "codex"}); err == nil {
		t.Fatal("a second bot took the same name")
	}
	if _, err := service.Create(Draft{Name: "Nameless"}); err == nil {
		t.Fatal("a bot was created without an agent")
	}
}

func TestConversationsStartWithFreshInstructions(t *testing.T) {
	service, _, workspaces, sessions := newTestService(t)
	atlas, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	pixel, err := service.Create(Draft{Name: "Pixel", ProviderIdentifier: "codex", Avatar: Avatar{Temperament: "shy"}})
	if err != nil {
		t.Fatal(err)
	}
	editSoul(t, service, atlas.ID, func(string) string { return "Calm and thorough." })
	editSoul(t, service, pixel.ID, func(soul string) string { return soul + "\n# Pixel\n\nA designer with taste." })

	terminalID, err := service.StartConversation(atlas.ID, "  Check the servers  ")
	if err != nil {
		t.Fatal(err)
	}
	if !domain.IsAgentTerminal(atlas.TaskID, terminalID) || terminalID == domain.AgentTerminalID(atlas.TaskID) {
		t.Fatalf("terminal = %q", terminalID)
	}
	started := workspaces.started[0]
	if started.Prompt != "Check the servers" || started.ProviderIdentifier != "claude-code" || started.SessionID != "" {
		t.Fatalf("started = %+v", started)
	}
	for _, name := range instructionFileNames {
		content, err := os.ReadFile(filepath.Join(atlas.Folder, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, expected := range []string{"# You are Atlas", "Calm and thorough.", "**Pixel**: A designer with taste.", "--bot \"Atlas\""} {
			if !strings.Contains(string(content), expected) {
				t.Fatalf("%s misses %q:\n%s", name, expected, content)
			}
		}
	}

	ended := time.Now()
	sessions.sessions = []domain.AgentSession{
		{ID: "s2", TerminalID: terminalID, StartedAt: ended},
		{ID: "s1", TerminalID: "old-terminal", StartedAt: ended.Add(-time.Hour), EndedAt: &ended},
	}
	conversations, err := service.Conversations(atlas.ID)
	if err != nil || len(conversations) != 2 || !conversations[0].Running || conversations[1].Running {
		t.Fatalf("conversations = %+v, %v", conversations, err)
	}

	resumed, err := service.ResumeConversation(atlas.ID, "s1", "And the disks?")
	if err != nil || resumed != "old-terminal" || workspaces.started[1].SessionID != "s1" || workspaces.started[1].Prompt != "And the disks?" {
		t.Fatalf("resumed = %q, %v, %+v", resumed, err, workspaces.started)
	}
	if again, _ := service.ResumeConversation(atlas.ID, "s2", ""); again != terminalID || len(workspaces.started) != 2 {
		t.Fatal("a running conversation was started again")
	}
	if _, err := service.ResumeConversation(atlas.ID, "s2", "And the disks?"); err == nil {
		t.Fatal("a message to a running conversation was dropped silently")
	}
	if _, err := service.ResumeConversation(atlas.ID, "elsewhere", ""); err == nil {
		t.Fatal("a conversation of another bot was resumed")
	}
}

func TestDeleteForgetsTheBotAndItsFolder(t *testing.T) {
	service, projects, _, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	if err := service.Delete(bot.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(bot.Folder); !os.IsNotExist(err) {
		t.Fatalf("folder left: %v", err)
	}
	if len(projects.removed) != 1 || projects.removed[0] != bot.ProjectID {
		t.Fatalf("removed = %v", projects.removed)
	}
	if found, _ := FindByName(service, "Atlas"); found.ID != "" {
		t.Fatal("the bot is still found")
	}
}

func TestSummarizeKeepsTheFirstLineThatSaysSomething(t *testing.T) {
	if summary := summarize("\n# \n> Grumpy but reliable ops bot.\nMore"); summary != "Grumpy but reliable ops bot." {
		t.Fatalf("summary = %q", summary)
	}
}

func TestActivityKeepsWhatTheBotDidNewestFirst(t *testing.T) {
	service, _, _, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	if activities, err := service.Activity(bot.ID); err != nil || len(activities) != 0 {
		t.Fatalf("activities = %+v, %v", activities, err)
	}
	if err := Record(service, bot.ID, Activity{Kind: ActivityCommand, Action: "schedule create", Detail: "--title Backup"}); err != nil {
		t.Fatal(err)
	}
	if err := Record(service, bot.ID, Activity{Kind: ActivityMessage, Action: "message received", Detail: strings.Repeat("a", 2000)}); err != nil {
		t.Fatal(err)
	}
	activities, err := service.Activity(bot.ID)
	if err != nil || len(activities) != 2 {
		t.Fatalf("activities = %+v, %v", activities, err)
	}
	if activities[0].Kind != ActivityMessage || activities[1].Action != "schedule create" || activities[1].At.IsZero() {
		t.Fatalf("activities = %+v", activities)
	}
	if length := len([]rune(activities[0].Detail)); length != maximumActivityDetail+1 {
		t.Fatalf("detail kept %d characters", length)
	}
}

func TestReactionsOpenAConversationWhenTheirEventHappens(t *testing.T) {
	service, _, workspaces, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	if _, err := SetReaction(service, bot.ID, "lunch-time", "Eat"); err == nil {
		t.Fatal("an unknown event was accepted")
	}
	if _, err := SetReaction(service, bot.ID, EventComputerWoke, "Check the servers"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetReaction(service, bot.ID, EventComputerWoke, "Check the servers again"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetReaction(service, bot.ID, EventOverdriveStarted, "Say hello"); err != nil {
		t.Fatal(err)
	}
	// Changing the bot keeps its reactions.
	if _, err := service.Update(bot.ID, Draft{Name: "Atlas", ProviderIdentifier: "codex"}); err != nil {
		t.Fatal(err)
	}
	reactions, _ := service.Reactions(bot.ID)
	if len(reactions) != 2 || reactions[0].Prompt != "Check the servers again" {
		t.Fatalf("reactions = %+v", reactions)
	}

	React(service, EventComputerWoke, "It slept for 2h0m0s.")
	if len(workspaces.started) != 1 || workspaces.started[0].Prompt != jobHeader+"The computer just woke from sleep. It slept for 2h0m0s.\n\nCheck the servers again"+backgroundNote {
		t.Fatalf("started = %+v", workspaces.started)
	}
	activities, _ := service.Activity(bot.ID)
	if len(activities) != 1 || activities[0].Kind != ActivityEvent {
		t.Fatalf("activities = %+v", activities)
	}

	if reactions, _ := RemoveReaction(service, bot.ID, EventComputerWoke); len(reactions) != 1 || reactions[0].Event != EventOverdriveStarted {
		t.Fatalf("reactions = %+v", reactions)
	}
}

func TestDeletingAConversationRemovesWhatItScheduled(t *testing.T) {
	service, _, workspaces, sessions := newTestService(t)
	testSchedules.deleted = nil
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	kept, _ := service.StartConversation(bot.ID, "")
	deleted, _ := service.StartConversation(bot.ID, "")
	sessions.sessions = []domain.AgentSession{{ID: "s1", TerminalID: kept}, {ID: "s2", TerminalID: deleted}}
	for _, activity := range []Activity{
		{Kind: ActivityCommand, Action: "schedule create", TerminalID: deleted, ScheduleID: "backup"},
		{Kind: ActivityCommand, Action: "schedule create", TerminalID: kept, ScheduleID: "report"},
		{Kind: ActivityCommand, Action: "schedule create", TerminalID: deleted, ScheduleID: "cleanup"},
	} {
		_ = Record(service, bot.ID, activity)
	}

	removed, err := service.DeleteConversation(bot.ID, deleted)
	if err != nil || removed != 2 {
		t.Fatalf("removed = %d, %v", removed, err)
	}
	if !slices.Equal(testSchedules.deleted, []string{"cleanup", "backup"}) {
		t.Fatalf("deleted = %v", testSchedules.deleted)
	}
	if workspaces.running[deleted] || !workspaces.running[kept] {
		t.Fatal("the wrong agent was stopped")
	}
	if len(sessions.sessions) != 1 || sessions.sessions[0].ID != "s1" {
		t.Fatalf("sessions = %+v", sessions.sessions)
	}
	if _, err := service.DeleteConversation(bot.ID, "another-task:agent"); err == nil {
		t.Fatal("a conversation of another bot was deleted")
	}
}

func TestABotWorkingOnItsOwnStaysSilentUnlessItTellsSomething(t *testing.T) {
	service, _, workspaces, sessions := newTestService(t)
	if _, err := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"}); err != nil {
		t.Fatal(err)
	}
	bot, _ := FindByName(service, "Atlas")
	quiet, _ := StartInBackground(service, bot.ID, "cve", "Check the CVE", "")
	told, _ := StartInBackground(service, bot.ID, "servers", "Check the servers", "")
	if !strings.HasSuffix(workspaces.started[0].Prompt, backgroundNote) {
		t.Fatalf("prompt = %q", workspaces.started[0].Prompt)
	}
	sessions.sessions = []domain.AgentSession{{ID: "quiet", TerminalID: quiet}, {ID: "told", TerminalID: told}}
	if conversations, _ := service.Conversations(bot.ID); len(conversations) != 0 {
		t.Fatalf("conversations = %+v", conversations)
	}

	if err := Tell(service, bot.ID, told, "The disk is full"); err != nil {
		t.Fatal(err)
	}
	if conversations, _ := service.Conversations(bot.ID); len(conversations) != 1 || conversations[0].TerminalID != told {
		t.Fatalf("conversations = %+v", conversations)
	}

	sessions.deleted = make(chan string, 1)
	ObserveAgentStatus(service, domain.AgentStatusChangedEvent{TaskID: bot.TaskID, TerminalID: quiet, Status: domain.TaskStatusCompleted})
	if !Silent(service, bot.TaskID) {
		t.Fatal("the end of a background turn was announced")
	}
	if deleted := <-sessions.deleted; deleted != "quiet" {
		t.Fatalf("deleted = %s", deleted)
	}
	if workspaces.running[quiet] {
		t.Fatal("the background agent still runs")
	}
	// The conversation the bot told something in is not deleted.
	ObserveAgentStatus(service, domain.AgentStatusChangedEvent{TaskID: bot.TaskID, TerminalID: told, Status: domain.TaskStatusCompleted})
	if len(sessions.sessions) != 1 || sessions.sessions[0].ID != "told" {
		t.Fatalf("sessions = %+v", sessions.sessions)
	}
	ObserveAgentStatus(service, domain.AgentStatusChangedEvent{TaskID: bot.TaskID, TerminalID: bot.TaskID + ":other", Status: domain.TaskStatusCompleted})
	if Silent(service, bot.TaskID) {
		t.Fatal("a conversation of the user stays silent")
	}
}

func TestTurnedOffBotsReactToNothing(t *testing.T) {
	service, _, workspaces, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	_, _ = SetReaction(service, bot.ID, EventOverdriveStarted, "Say hello")
	if err := service.SetEnabled(false); err != nil || service.Enabled() {
		t.Fatalf("enabled = %v, %v", service.Enabled(), err)
	}
	React(service, EventOverdriveStarted, "")
	if _, err := StartInBackground(service, bot.ID, "check", "Check", ""); err == nil || len(workspaces.started) != 0 {
		t.Fatalf("a turned off bot started: %+v", workspaces.started)
	}
}

func TestConversationsAreTitledFromHowTheyStarted(t *testing.T) {
	service, _, _, sessions := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	asked, _ := service.StartConversation(bot.ID, "  Write me a report on the CVE of the last day, the critical ones first, then the rest  ")
	scheduled, _ := StartInBackground(service, bot.ID, "cve", "Long prompt", "Morning CVE report")
	empty, _ := service.StartConversation(bot.ID, "")
	_ = Tell(service, bot.ID, scheduled, "Two critical CVE")
	sessions.sessions = []domain.AgentSession{
		{ID: "a", TerminalID: asked}, {ID: "s", TerminalID: scheduled},
		{ID: "e", TerminalID: empty, ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "x"},
	}
	conversations, _ := service.Conversations(bot.ID)
	titles := map[string]string{}
	for _, conversation := range conversations {
		titles[conversation.TerminalID] = conversation.Title
	}
	if titles[asked] != "Write me a report on the CVE of the last day, the critical…" ||
		titles[scheduled] != "Morning CVE report" || titles[empty] != "Check the backups" {
		t.Fatalf("titles = %+v", titles)
	}

	if err := service.RenameConversation(bot.ID, asked, "CVE"); err != nil {
		t.Fatal(err)
	}
	if err := service.RenameConversation(bot.ID, "another-task:agent", "CVE"); err == nil {
		t.Fatal("a conversation of another bot was renamed")
	}
	conversations, _ = service.Conversations(bot.ID)
	for _, conversation := range conversations {
		if conversation.TerminalID == asked && conversation.Title != "CVE" {
			t.Fatalf("title = %q", conversation.Title)
		}
	}
}

func TestTheSettingsOfABotAreSavedAndGivenToItsAgent(t *testing.T) {
	service, _, _, _ := newTestService(t)
	bot, err := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	if bot.Servers == nil || bot.LeftOutOverdriveTools == nil || bot.Choice.Model != "" {
		t.Fatalf("a bot with nothing set = %+v", bot.AgentSettings)
	}

	updated, err := service.Update(bot.ID, Draft{
		Name: "Atlas", ProviderIdentifier: "claude-code",
		AgentSettings: AgentSettings{
			Choice:            domain.ModelChoice{Model: " opus ", Effort: "high"},
			ProfileIdentifier: "reviewer",
			Servers: []ServerSelection{
				{ServerID: "docs", LeftOutTools: []string{"delete", " delete ", "write"}},
				{ServerID: "docs"}, {ServerID: " "}, {ServerID: "search"},
			},
			LeftOutOverdriveTools: []string{"app_run", "app_run", ""},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	expected := AgentSettings{
		Choice:            domain.ModelChoice{Model: "opus", Effort: "high"},
		ProfileIdentifier: "reviewer",
		Servers: []ServerSelection{
			{ServerID: "docs", LeftOutTools: []string{"delete", "write"}},
			{ServerID: "search", LeftOutTools: []string{}},
		},
		LeftOutOverdriveTools: []string{"app_run"},
	}
	if !reflect.DeepEqual(updated.AgentSettings, expected) {
		t.Fatalf("settings = %+v, want %+v", updated.AgentSettings, expected)
	}

	listed, _ := service.List()
	if !reflect.DeepEqual(listed[0].AgentSettings, expected) {
		t.Fatalf("saved settings = %+v", listed[0].AgentSettings)
	}
	if settings, found := SettingsOfProject(service, updated.ProjectID); !found || !reflect.DeepEqual(settings, expected) {
		t.Fatalf("the settings the agent starts with = %+v, %v", settings, found)
	}
	if _, found := SettingsOfProject(service, "another-project"); found {
		t.Fatal("a project that is no bot has settings")
	}
}

func TestABotSavedBeforeItsSettingsExistedStartsAsItAlwaysDid(t *testing.T) {
	service, _, _, _ := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	old := "name: Atlas\nagent: claude-code\nprojectId: " + bot.ProjectID + "\ncreatedAt: 2026-01-01T00:00:00Z\n"
	if err := os.WriteFile(filepath.Join(bot.Folder, configurationFileName), []byte(old), fileMode); err != nil {
		t.Fatal(err)
	}
	started, found := SettingsOfProject(service, bot.ProjectID)
	if !found || started.Choice != (domain.ModelChoice{}) || started.ProfileIdentifier != "" || len(started.Servers) != 0 || len(started.LeftOutOverdriveTools) != 0 || started.Servers == nil {
		t.Fatalf("settings = %+v", started)
	}
}
