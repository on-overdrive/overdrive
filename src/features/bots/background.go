package bots

import (
	"strings"
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// backgroundNote ends the prompt of a conversation the user did not open.
const backgroundNote = "\n\n(This conversation runs in the background: the user does not see it and gets no notification. " +
	"Only if something deserves their attention, run `\"$OVERDRIVE_CLI\" bot tell --message \"<what to tell them>\"`: " +
	"the conversation then shows to them with a notification, and they read what you answer in it. " +
	"Otherwise just finish your turn without a word for them: the conversation is then deleted.)"

// jobHeader starts the prompt of a run on an event or a schedule: the chat
// shows it as a message from Overdrive rather than from the user. It is the
// header the frontend reads in relayed-message.ts.
const jobHeader = "A message from Overdrive, not from the user:\n\n"

// continuedNote ends the prompt that continues a conversation the user sees.
const continuedNote = "\n\n(This continues the conversation in the background, and the user gets no notification. " +
	"Only if something deserves their attention, run `\"$OVERDRIVE_CLI\" bot tell --message \"<what to tell them>\"`: " +
	"they then get a notification, and read what you answer here. " +
	"Otherwise just finish your turn without a word for them.)"

// backgroundRun is a conversation a bot runs on its own, on an event or a
// schedule.
type backgroundRun struct {
	botID string
	// hidden holds until the bot tells the user something in it.
	hidden bool
	// dismissed tells that its turn ended with nothing to tell.
	dismissed bool
}

// background follows the conversations the bots opened on their own, and
// the tasks whose last change of status came from one of them.
type background struct {
	mutex sync.Mutex
	runs  map[string]*backgroundRun
	quiet map[string]bool
}

func (runs *background) hidden(terminalID string) bool {
	runs.mutex.Lock()
	defer runs.mutex.Unlock()
	run, found := runs.runs[terminalID]
	return found && run.hidden
}

// WorksAlone reports whether a bot holds a conversation on its own, on an
// event or a schedule, which the user does not see.
func WorksAlone(service *Service, terminalID string) bool {
	return service.background.hidden(terminalID)
}

// StartInBackground makes a bot work on a job without the user seeing or
// hearing of it, unless the bot tells them something. The job goes on in the
// conversation of its last run when there is one, else in a new one.
func StartInBackground(service *Service, botID string, job string, prompt string, title string) (string, error) {
	if !service.Enabled() {
		return "", failures.New(failures.KindInvalidInput, "the bots are turned off in the settings")
	}
	conversation, err := service.runJob(botID, job, prompt, title)
	if err != nil {
		return "", err
	}
	service.background.mutex.Lock()
	if service.background.runs == nil {
		service.background.runs = map[string]*backgroundRun{}
	}
	service.background.runs[conversation.TerminalID] = &backgroundRun{botID: botID, hidden: !conversation.Shown}
	service.background.mutex.Unlock()
	return conversation.TerminalID, nil
}

// ObserveAgentStatus follows the agents of the bots: a conversation opened in
// the background that ends its turn with nothing to tell goes away. It runs
// before the status of the task changes, which then stays quiet.
func ObserveAgentStatus(service *Service, change domain.AgentStatusChangedEvent) {
	runs := &service.background
	runs.mutex.Lock()
	run, found := runs.runs[change.TerminalID]
	if runs.quiet == nil {
		runs.quiet = map[string]bool{}
	}
	runs.quiet[change.TaskID] = found
	endsTurn := change.Status == domain.TaskStatusCompleted || change.Status == domain.TaskStatusWaitingForInput ||
		change.Status == domain.TaskStatusFailed
	dismiss := found && run.hidden && !run.dismissed && endsTurn
	if dismiss {
		run.dismissed = true
	}
	runs.mutex.Unlock()
	if dismiss {
		go service.dismiss(change.TaskID, change.TerminalID)
	}
}

// Silent reports whether the last change of status of a task came from a
// conversation a bot opened on its own, which tells nothing to the user.
func Silent(service *Service, taskID string) bool {
	service.background.mutex.Lock()
	defer service.background.mutex.Unlock()
	return service.background.quiet[taskID]
}

// dismiss ends a conversation opened in the background and forgets it; what
// the bot did in it stays.
func (service *Service) dismiss(taskID string, terminalID string) {
	_ = service.workspaces.Stop(terminalID)
	sessions, err := service.sessions.List(taskID)
	if err != nil {
		return
	}
	for _, session := range sessions {
		if session.TerminalID == terminalID {
			_ = service.sessions.Delete(session.ID)
		}
	}
}

// Tell lets a bot say something to the user from one of its conversations:
// the conversation shows, if it ran in the background, and a notification
// carries the message.
func Tell(service *Service, botID string, terminalID string, message string) error {
	message = strings.TrimSpace(message)
	if message == "" {
		return failures.New(failures.KindInvalidInput, "write what to tell the user")
	}
	bot, err := service.bot(botID)
	if err != nil {
		return err
	}
	service.background.mutex.Lock()
	if run, found := service.background.runs[terminalID]; found {
		if run.dismissed {
			service.background.mutex.Unlock()
			return failures.New(failures.KindInvalidInput, "this conversation already ended")
		}
		run.hidden = false
	}
	service.background.mutex.Unlock()
	service.showJob(botID, terminalID)
	_ = Record(service, botID, Activity{Kind: ActivityMessage, Action: "told you", Detail: message, TerminalID: terminalID})
	if service.publisher != nil {
		service.publisher.Publish(domain.EventBotMessage, domain.BotMessageEvent{
			BotID: bot.ID, TaskID: bot.TaskID, Name: bot.Name, Message: message,
		})
	}
	return nil
}
