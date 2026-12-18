package bots

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// jobsFileName keeps the last conversation of each job, by job.
	jobsFileName = "jobs.json"
	// stopTimeout bounds the wait for an agent to end before it runs again.
	stopTimeout = 10 * time.Second
	// stopCheckInterval is how often the end of the agent is looked for.
	stopCheckInterval = 50 * time.Millisecond
)

// jobConversation is the conversation a job last ran in, which its next run
// continues.
type jobConversation struct {
	TerminalID string `json:"terminalId"`
	// Shown tells that the user sees the conversation, as the bot told them
	// something in it.
	Shown bool `json:"shown"`
	// RanAt is when the job last ran.
	RanAt *time.Time `json:"ranAt,omitempty"`
}

// ReactionJob names what a bot does on an event, from one run to the next.
func ReactionJob(event string) string { return "reaction:" + event }

// ScheduleJob names what a bot does on a schedule, from one run to the next.
func ScheduleJob(scheduleID string) string { return "schedule:" + scheduleID }

func (store store) jobs(botID string) map[string]jobConversation {
	jobs := map[string]jobConversation{}
	content, err := os.ReadFile(filepath.Join(store.folderOf(botID), jobsFileName))
	if err == nil {
		_ = json.Unmarshal(content, &jobs)
	}
	return jobs
}

// changeJobs changes the conversations of the jobs of a bot. A failure costs
// a new conversation at the next run, so it stops nothing.
func (service *Service) changeJobs(botID string, change func(map[string]jobConversation)) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	jobs := service.store.jobs(botID)
	change(jobs)
	content, err := json.MarshalIndent(jobs, "", "  ")
	if err == nil {
		err = writeFile(filepath.Join(service.store.folderOf(botID), jobsFileName), string(content))
	}
	if err != nil {
		slog.Error("keeping the conversations of the jobs of a bot", "error", err)
	}
}

// showJob notes that the user now sees the conversation of a job.
func (service *Service) showJob(botID string, terminalID string) {
	service.changeJobs(botID, func(jobs map[string]jobConversation) {
		for job, conversation := range jobs {
			if conversation.TerminalID == terminalID {
				conversation.Shown = true
				jobs[job] = conversation
			}
		}
	})
}

// hiddenJobs returns the conversations of the jobs the user does not see. It
// outlives the application, unlike the background runs.
func (service *Service) hiddenJobs(botID string) map[string]bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	hidden := map[string]bool{}
	for _, conversation := range service.store.jobs(botID) {
		if !conversation.Shown {
			hidden[conversation.TerminalID] = true
		}
	}
	return hidden
}

// lastRun returns when a job last ran, if it did.
func (service *Service) lastRun(botID string, job string) (time.Time, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	last, found := service.store.jobs(botID)[job]
	if !found || last.RanAt == nil {
		return time.Time{}, false
	}
	return *last.RanAt, true
}

// runJob continues the conversation of the last run of a job with the prompt,
// or opens one when there is none to continue. The prompt reads as a message
// from Overdrive, not from the user.
func (service *Service) runJob(botID string, job string, prompt string, title string) (jobConversation, error) {
	service.mutex.Lock()
	last, found := service.store.jobs(botID)[job]
	service.mutex.Unlock()
	ranAt := time.Now()
	if found {
		note := backgroundNote
		if last.Shown {
			note = continuedNote
		}
		continued, err := service.continueJob(botID, last.TerminalID, jobHeader+strings.TrimSpace(prompt+note))
		if err != nil {
			slog.Warn("continuing the conversation of a bot, a new one opens", "error", err)
		}
		if continued {
			last.RanAt = &ranAt
			service.changeJobs(botID, func(jobs map[string]jobConversation) { jobs[job] = last })
			return last, nil
		}
	}
	terminalID, err := StartTitled(service, botID, jobHeader+strings.TrimSpace(prompt+backgroundNote), title)
	if err != nil {
		return jobConversation{}, err
	}
	opened := jobConversation{TerminalID: terminalID, RanAt: &ranAt}
	service.changeJobs(botID, func(jobs map[string]jobConversation) { jobs[job] = opened })
	return opened, nil
}

// continueJob runs the agent of a conversation again with the prompt. It
// reports false when the conversation cannot go on: the user deleted it, its
// agent cannot resume it, or is at work or asking the user something.
func (service *Service) continueJob(botID string, terminalID string, prompt string) (bool, error) {
	bot, err := service.bot(botID)
	if err != nil {
		return false, err
	}
	session, found, err := service.sessionIn(bot.TaskID, terminalID)
	if err != nil || !found || !session.Resumable() || session.ProviderIdentifier != bot.ProviderIdentifier {
		return false, err
	}
	if service.workspaces.Running(terminalID) {
		if service.workspaces.Busy(bot.TaskID, terminalID) {
			return false, nil
		}
		// The agent waits at its prompt: it starts again with the new one.
		if err := service.stopAndWait(bot.TaskID, terminalID); err != nil {
			return false, err
		}
	}
	_, err = service.start(botID, session.ID, prompt)
	return err == nil, err
}

// stopAndWait ends the agent of a conversation and waits until its session
// is recorded as ended: that record would otherwise end its next run.
func (service *Service) stopAndWait(taskID string, terminalID string) error {
	if err := service.workspaces.Stop(terminalID); err != nil {
		return err
	}
	deadline := time.Now().Add(stopTimeout)
	for time.Now().Before(deadline) {
		session, found, err := service.sessionIn(taskID, terminalID)
		if err != nil {
			return err
		}
		if !found || session.EndedAt != nil {
			return nil
		}
		time.Sleep(stopCheckInterval)
	}
	return failures.New(failures.KindConflict, "the agent of the conversation did not stop")
}

// sessionIn returns the latest session of a conversation.
func (service *Service) sessionIn(taskID string, terminalID string) (domain.AgentSession, bool, error) {
	sessions, err := service.sessions.List(taskID)
	if err != nil {
		return domain.AgentSession{}, false, err
	}
	// The newest come first.
	for _, session := range sessions {
		if session.TerminalID == terminalID {
			return session, true, nil
		}
	}
	return domain.AgentSession{}, false, nil
}
