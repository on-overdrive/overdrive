package bots

import (
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// restarted returns the service as after the application quit and opened
// again: the agents ended, and only what is on disk is known.
func restarted(service *Service, workspaces *fakeWorkspaces, sessions *fakeSessions) *Service {
	ended := time.Now()
	for index := range sessions.sessions {
		sessions.sessions[index].EndedAt = &ended
	}
	workspaces.running = map[string]bool{}
	return NewService(service.store.directory, service.projects, workspaces, sessions, service.trust,
		service.schedules, service.settings, service.prompts, nil, nil)
}

func reactingBot(t *testing.T) (*Service, Bot, *fakeWorkspaces, *fakeSessions) {
	t.Helper()
	service, _, workspaces, sessions := newTestService(t)
	bot, err := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SetReaction(service, bot.ID, EventComputerWoke, "Report the CVE"); err != nil {
		t.Fatal(err)
	}
	return service, bot, workspaces, sessions
}

func openSession(sessions *fakeSessions, id string, terminalID string) {
	sessions.sessions = append(sessions.sessions, domain.AgentSession{
		ID: id, TerminalID: terminalID, ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "provider-" + id,
	})
}

func TestAReactionContinuesTheConversationItToldTheUserSomethingIn(t *testing.T) {
	service, bot, workspaces, sessions := reactingBot(t)
	React(service, EventComputerWoke, "")
	terminalID := workspaces.started[0].TerminalID
	openSession(sessions, "report", terminalID)
	if err := Tell(service, bot.ID, terminalID, "Two critical CVE"); err != nil {
		t.Fatal(err)
	}

	service = restarted(service, workspaces, sessions)
	React(service, EventComputerWoke, "")
	continued := workspaces.started[1]
	if continued.TerminalID != terminalID || continued.SessionID != "report" || !strings.HasSuffix(continued.Prompt, continuedNote) {
		t.Fatalf("continued = %+v", continued)
	}

	// With nothing to tell this time, the conversation stays, in silence.
	ObserveAgentStatus(service, domain.AgentStatusChangedEvent{TaskID: bot.TaskID, TerminalID: terminalID, Status: domain.TaskStatusCompleted})
	if !Silent(service, bot.TaskID) || service.background.runs[terminalID].dismissed {
		t.Fatal("a conversation the user sees was dismissed or announced")
	}
	if conversations, _ := service.Conversations(bot.ID); len(conversations) != 1 {
		t.Fatalf("conversations = %+v", conversations)
	}
}

func TestAReactionInterruptedByTheEndOfTheApplicationStaysHiddenAndGoesOn(t *testing.T) {
	service, bot, workspaces, sessions := reactingBot(t)
	React(service, EventComputerWoke, "")
	terminalID := workspaces.started[0].TerminalID
	openSession(sessions, "report", terminalID)

	service = restarted(service, workspaces, sessions)
	if conversations, _ := service.Conversations(bot.ID); len(conversations) != 0 {
		t.Fatalf("conversations = %+v", conversations)
	}
	React(service, EventComputerWoke, "")
	if continued := workspaces.started[1]; continued.SessionID != "report" || !strings.HasSuffix(continued.Prompt, backgroundNote) {
		t.Fatalf("continued = %+v", continued)
	}
	if err := Tell(service, bot.ID, terminalID, "Two critical CVE"); err != nil {
		t.Fatal(err)
	}
	if conversations, _ := service.Conversations(bot.ID); len(conversations) != 1 {
		t.Fatalf("conversations = %+v", conversations)
	}
}

func TestAnAgentAtItsPromptStartsAgainOnceItsSessionEnded(t *testing.T) {
	service, _, workspaces, sessions := reactingBot(t)
	React(service, EventComputerWoke, "")
	terminalID := workspaces.started[0].TerminalID
	openSession(sessions, "report", terminalID)
	stopped := 0
	workspaces.onStop = func(string) {
		stopped++
		ended := time.Now()
		sessions.sessions[0].EndedAt = &ended
	}
	React(service, EventComputerWoke, "")
	if stopped != 1 || len(workspaces.started) != 2 || workspaces.started[1].SessionID != "report" {
		t.Fatalf("stopped %d times, started = %+v", stopped, workspaces.started)
	}
}

func TestAJobOpensAConversationWhenItsLastOneCannotGoOn(t *testing.T) {
	cases := map[string]func(*fakeWorkspaces, *fakeSessions){
		"deleted":       func(_ *fakeWorkspaces, sessions *fakeSessions) { sessions.sessions = nil },
		"not resumable": func(_ *fakeWorkspaces, sessions *fakeSessions) { sessions.sessions[0].ProviderSessionIdentifier = "" },
		"another agent": func(_ *fakeWorkspaces, sessions *fakeSessions) { sessions.sessions[0].ProviderIdentifier = "codex" },
		"at work": func(workspaces *fakeWorkspaces, sessions *fakeSessions) {
			workspaces.busy[sessions.sessions[0].TerminalID] = true
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			service, _, workspaces, sessions := reactingBot(t)
			React(service, EventComputerWoke, "")
			openSession(sessions, "report", workspaces.started[0].TerminalID)
			change(workspaces, sessions)
			React(service, EventComputerWoke, "")
			if len(workspaces.started) != 2 || workspaces.started[1].SessionID != "" || workspaces.started[1].TerminalID == workspaces.started[0].TerminalID {
				t.Fatalf("started = %+v", workspaces.started)
			}
		})
	}
}

func TestEachJobHasItsOwnConversation(t *testing.T) {
	service, bot, workspaces, sessions := reactingBot(t)
	first, _ := StartInBackground(service, bot.ID, ScheduleJob("backup"), "Check the backups", "Backups")
	openSession(sessions, "backup", first)
	second, _ := StartInBackground(service, bot.ID, ScheduleJob("disks"), "Check the disks", "Disks")
	if first == second || workspaces.started[1].SessionID != "" {
		t.Fatalf("started = %+v", workspaces.started)
	}
}

func TestOverdriveOpeningAgainSoonIsARestartTheBotDoesNotReactTo(t *testing.T) {
	service, _, workspaces, sessions := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	if _, err := SetReaction(service, bot.ID, EventOverdriveStarted, "Report the CVE"); err != nil {
		t.Fatal(err)
	}
	React(service, EventOverdriveStarted, "")
	if len(workspaces.started) != 1 || !strings.HasPrefix(workspaces.started[0].Prompt, jobHeader+"Overdrive just opened.") {
		t.Fatalf("started = %+v", workspaces.started)
	}
	openSession(sessions, "report", workspaces.started[0].TerminalID)

	service = restarted(service, workspaces, sessions)
	React(service, EventOverdriveStarted, "")
	if len(workspaces.started) != 1 {
		t.Fatalf("reacted to a restart: %+v", workspaces.started)
	}

	longAgo := time.Now().Add(-2 * restartWindow)
	service.changeJobs(bot.ID, func(jobs map[string]jobConversation) {
		job := jobs[ReactionJob(EventOverdriveStarted)]
		job.RanAt = &longAgo
		jobs[ReactionJob(EventOverdriveStarted)] = job
	})
	React(service, EventOverdriveStarted, "")
	if len(workspaces.started) != 2 || workspaces.started[1].SessionID != "report" {
		t.Fatalf("started = %+v", workspaces.started)
	}
}

func TestTheHeaderOfAMessageFromOverdriveIsNoTitle(t *testing.T) {
	if title := titleOf(jobHeader + "Overdrive just opened.\n\nReport the CVE"); title != "Overdrive just opened." {
		t.Fatalf("title = %q", title)
	}
}
