package usage

import (
	"encoding/json"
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

	mutex   sync.RWMutex
	byAgent map[string]domain.AgentUsage
	account Account
}

// Account holds the plan limits shared by every Claude Code task.
type Account struct {
	FiveHour  *domain.UsageWindow `json:"fiveHour"`
	SevenDay  *domain.UsageWindow `json:"sevenDay"`
	UpdatedAt time.Time           `json:"updatedAt"`
}

// NewTracker returns an empty tracker publishing changes on the bus.
func NewTracker(publisher eventbus.Publisher) *Tracker {
	return &Tracker{publisher: publisher, now: time.Now, byAgent: map[string]domain.AgentUsage{}}
}

// RecordStatusLine stores the usage a Claude Code status line reported for
// one agent of a task.
func (tracker *Tracker) RecordStatusLine(taskID string, agentID string, payload json.RawMessage) {
	usage, err := ParseStatusLine(taskID, payload, tracker.now())
	if err != nil {
		return
	}
	usage.AgentID = agentID
	tracker.mutex.Lock()
	tracker.byAgent[agentID] = usage
	if usage.FiveHour != nil || usage.SevenDay != nil {
		tracker.account = Account{FiveHour: usage.FiveHour, SevenDay: usage.SevenDay, UpdatedAt: usage.UpdatedAt}
	}
	tracker.mutex.Unlock()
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

func current(window *domain.UsageWindow, now time.Time) *domain.UsageWindow {
	if window == nil || !window.ResetsAt.After(now) {
		return nil
	}
	return window
}

// Service lets the frontend read the usage.
type Service struct {
	tracker *Tracker
}

// NewService returns the frontend facade of the tracker.
func NewService(tracker *Tracker) *Service {
	return &Service{tracker: tracker}
}

// Current returns the usage of every task and the plan limits.
func (service *Service) Current() Snapshot {
	return service.tracker.Snapshot()
}
