package usage

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// Tracker keeps the latest usage of each task in memory; plan limits are
// those of the most recent report, since every task shares the account.
type Tracker struct {
	publisher eventbus.Publisher
	now       func() time.Time
	settings  SettingsStore
	// projectsDirectory holds the Claude Code transcripts, read to count tokens.
	projectsDirectory string
	// transcripts keeps what was read of them.
	transcripts transcriptLogs

	// dailyMutex lets one reading of the token history run at a time.
	dailyMutex sync.Mutex

	mutex   sync.RWMutex
	byAgent map[string]domain.AgentUsage
	account Account
	history []Sample
	// calibration is the latest price of one percent of each limit.
	calibration calibration
	// otherAccount tells whether an agent runs with another Claude account
	// than the default one, whose plan limits are not those shown; nil when
	// every agent runs with the default one.
	otherAccount func(taskID string, agentID string) bool
}

// UseAccounts tells the tracker which agents run with another Claude account
// than the default one: the plan limits they report are left out.
func (tracker *Tracker) UseAccounts(otherAccount func(taskID string, agentID string) bool) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()
	tracker.otherAccount = otherAccount
}

// Account holds the plan limits shared by every Claude Code task.
type Account struct {
	FiveHour  *domain.UsageWindow `json:"fiveHour"`
	SevenDay  *domain.UsageWindow `json:"sevenDay"`
	UpdatedAt time.Time           `json:"updatedAt"`
}

// NewTracker returns a tracker publishing changes on the bus, keeping the
// history of the plan limits in the settings and counting tokens in the
// Claude Code transcripts. Both may be absent.
func NewTracker(publisher eventbus.Publisher, settings SettingsStore, projectsDirectory string) *Tracker {
	return &Tracker{
		publisher:         publisher,
		now:               time.Now,
		settings:          settings,
		projectsDirectory: projectsDirectory,
		byAgent:           map[string]domain.AgentUsage{},
		history:           loadHistory(settings),
	}
}

// RecordStatusLine stores the usage a Claude Code status line reported for
// one agent of a task.
func (tracker *Tracker) RecordStatusLine(taskID string, agentID string, payload json.RawMessage) {
	usage, err := ParseStatusLine(taskID, payload, tracker.now())
	if err != nil {
		return
	}
	usage.AgentID = agentID
	tracker.mutex.RLock()
	otherAccount := tracker.otherAccount
	tracker.mutex.RUnlock()
	if otherAccount != nil && otherAccount(taskID, agentID) {
		// The limits of another subscription would mix with those shown.
		usage.FiveHour, usage.SevenDay = nil, nil
	}
	tracker.mutex.Lock()
	var history []Sample
	if usage.FiveHour != nil || usage.SevenDay != nil {
		account := Account{
			FiveHour:  freshest(tracker.account.FiveHour, usage.FiveHour),
			SevenDay:  freshest(tracker.account.SevenDay, usage.SevenDay),
			UpdatedAt: usage.UpdatedAt,
		}
		tracker.account = account
		// The plan limits are the account's: the usage published carries the
		// freshest, so the status bar never shows the stale share of a session.
		usage.FiveHour = account.FiveHour
		usage.SevenDay = account.SevenDay
		sample := Sample{At: usage.UpdatedAt}
		if account.FiveHour != nil {
			sample.FiveHour = account.FiveHour.UsedPercentage
			sample.FiveHourResetsAt = account.FiveHour.ResetsAt
		}
		if account.SevenDay != nil {
			sample.SevenDay = account.SevenDay.UsedPercentage
			sample.SevenDayResetsAt = account.SevenDay.ResetsAt
		}
		if next, added := appendSample(tracker.history, sample); added {
			tracker.history = next
			history = append([]Sample(nil), next...)
		}
	}
	tracker.byAgent[agentID] = usage
	tracker.mutex.Unlock()
	if history != nil && tracker.settings != nil {
		if encoded, err := json.Marshal(history); err == nil {
			_ = tracker.settings.Set(historySettingKey, string(encoded))
		}
	}
	tracker.publisher.Publish(domain.EventUsageChanged, usage)
}

// Snapshot is the usage known now.
type Snapshot struct {
	Tasks   []domain.AgentUsage `json:"tasks"`
	Account Account             `json:"account"`
}

// Snapshot returns the usage of every task and the plan limits, dropping
// windows whose reset time passed.
func (tracker *Tracker) Snapshot() Snapshot {
	tracker.mutex.RLock()
	defer tracker.mutex.RUnlock()
	now := tracker.now()
	snapshot := Snapshot{Tasks: []domain.AgentUsage{}, Account: Account{
		FiveHour:  current(tracker.account.FiveHour, now),
		SevenDay:  current(tracker.account.SevenDay, now),
		UpdatedAt: tracker.account.UpdatedAt,
	}}
	for _, usage := range tracker.byAgent {
		snapshot.Tasks = append(snapshot.Tasks, usage)
	}
	return snapshot
}

// freshest keeps the known window over an older report: a Claude Code
// session idle for a while keeps reporting what it last read, no window, a
// window that reset since or a lower share, while the share of a window only
// grows. Snapshot drops the known window once it resets.
func freshest(known *domain.UsageWindow, reported *domain.UsageWindow) *domain.UsageWindow {
	if reported == nil {
		return known
	}
	if known != nil && olderReading(reported.ResetsAt, reported.UsedPercentage, known.ResetsAt, known.UsedPercentage) {
		return known
	}
	return reported
}

// olderReading reports whether a share of a window was read before another:
// it belongs to an earlier window, or to the same one with less used.
func olderReading(resetsAt time.Time, percentage float64, laterResetsAt time.Time, laterPercentage float64) bool {
	return resetsAt.Before(laterResetsAt) || resetsAt.Equal(laterResetsAt) && percentage < laterPercentage
}

func current(window *domain.UsageWindow, now time.Time) *domain.UsageWindow {
	if window == nil || !window.ResetsAt.After(now) {
		return nil
	}
	return window
}

// Service lets the frontend read the usage and the warm prompt caches.
type Service struct {
	tracker  *Tracker
	sessions SessionLister
	// taskTitles names the tasks of the conversations Overdrive runs; nil
	// leaves the titles Claude Code gave them.
	taskTitles TaskTitles
	alerts     alertWatch
	// ledger tells the tasks of the conversations; nil leaves them out.
	ledger *Ledger
}

// TaskTitles gives the title of a task, empty for an unknown one.
type TaskTitles interface {
	TaskTitle(taskID string) string
	// TaskProject is the name of the project of a task; empty when unknown.
	TaskProject(taskID string) string
}

// UseTaskTitles names the conversations Overdrive runs after their task,
// which says more than the title Claude Code gave them at their start.
func UseTaskTitles(service *Service, titles TaskTitles) {
	service.taskTitles = titles
}

// NewService returns the frontend facade of the tracker. The sessions tell
// which transcripts hold the prompt caches of the agents; without them,
// none is reported.
func NewService(tracker *Tracker, sessions SessionLister) *Service {
	return &Service{
		tracker:  tracker,
		sessions: sessions,
		alerts:   alertWatch{announced: map[string]time.Time{}, woken: make(chan struct{}, 1)},
	}
}

// Current returns the usage of every task and the plan limits.
func (service *Service) Current() Snapshot {
	return service.tracker.Snapshot()
}

// TokenHistory returns the tokens Claude Code used each day on this
// computer, by model, reading the transcripts changed since the last time.
func (service *Service) TokenHistory() TokenHistory {
	history := service.tracker.RefreshTokenHistory()
	history.Tasks = map[string]TaskLabel{}
	if service.ledger != nil {
		if err := service.ledger.labelTasks(&history); err != nil {
			slog.Error("reading the tasks of the token history", "error", err)
		}
	}
	return history
}

// Report tells where a plan window, fiveHour or sevenDay, stands and where
// it is heading at its recent pace.
func (service *Service) Report(window string) (WindowReport, error) {
	report, err := service.tracker.Report(window)
	if err != nil {
		return report, err
	}
	service.placeConsumers(report.Consumers)
	return report, nil
}

// placeConsumers tells the task and terminal of the conversations Overdrive
// runs.
func (service *Service) placeConsumers(consumers []Consumer) {
	if service.sessions == nil || len(consumers) == 0 {
		return
	}
	sessions := map[string]domain.AgentSession{}
	for _, session := range service.sessions.ClaudeSessionsSince(service.tracker.now().Add(-learningSpan)) {
		if _, known := sessions[session.ProviderSessionIdentifier]; !known {
			sessions[session.ProviderSessionIdentifier] = session
		}
	}
	for index, consumer := range consumers {
		session, found := sessions[consumer.Conversation]
		if !found {
			continue
		}
		consumers[index].TaskID, consumers[index].TerminalID = session.TaskID, session.TerminalID
		if service.taskTitles != nil {
			if title := service.taskTitles.TaskTitle(session.TaskID); title != "" {
				consumers[index].Title = title
			}
			if project := service.taskTitles.TaskProject(session.TaskID); project != "" {
				consumers[index].Project = project
			}
		}
	}
}
