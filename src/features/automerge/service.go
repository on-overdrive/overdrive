package automerge

import (
	"context"
	"encoding/json"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	rulesKey   = "automerge.rules"
	watchesKey = "automerge.watches"
	// checkInterval is how often the pull requests to merge are read.
	checkInterval = 2 * time.Minute
)

// Service merges the pull requests of the tasks the user chose, once they
// meet the rules.
type Service struct {
	tasks     TaskSource
	forge     Forge
	settings  SettingsStore
	publisher eventbus.Publisher
	now       func() time.Time

	// saving orders the saves, so an older list never overwrites a newer one.
	saving   sync.Mutex
	mutex    sync.Mutex
	watches  map[string]*Status
	checking map[string]bool
	woken    chan struct{}
}

// NewService returns the automatic merge, with the tasks kept from the last
// launch.
func NewService(tasks TaskSource, forge Forge, settings SettingsStore, publisher eventbus.Publisher) *Service {
	service := &Service{
		tasks:     tasks,
		forge:     forge,
		settings:  settings,
		publisher: publisher,
		now:       time.Now,
		watches:   map[string]*Status{},
		checking:  map[string]bool{},
		woken:     make(chan struct{}, 1),
	}
	if value, found, err := settings.Get(watchesKey); err == nil && found {
		var saved []*Status
		if json.Unmarshal([]byte(value), &saved) == nil {
			for _, current := range saved {
				service.watches[current.TaskID] = current
			}
		}
	}
	return service
}

// Rules returns when a pull request merges, and how.
func (service *Service) Rules() Rules {
	rules := defaultRules()
	if value, found, err := service.settings.Get(rulesKey); err == nil && found {
		_ = json.Unmarshal([]byte(value), &rules)
	}
	return rules.normalized()
}

// SetRules changes the rules, and checks the pull requests again with them.
func (service *Service) SetRules(rules Rules) (Rules, error) {
	rules = rules.normalized()
	encoded, err := json.Marshal(rules)
	if err != nil {
		return Rules{}, err
	}
	if err := service.settings.Set(rulesKey, string(encoded)); err != nil {
		return Rules{}, err
	}
	service.wake()
	return rules, nil
}

// Statuses returns the automatic merge of every task that has one.
func (service *Service) Statuses() []Status {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	statuses := make([]Status, 0, len(service.watches))
	for taskID, current := range service.watches {
		status := *current
		status.Checking = service.checking[taskID]
		statuses = append(statuses, status)
	}
	sort.Slice(statuses, func(left, right int) bool { return statuses[left].TaskID < statuses[right].TaskID })
	return statuses
}

// Enable merges the pull request of a task once it meets the rules, and
// checks it at once.
func (service *Service) Enable(taskID string) (Status, error) {
	task, found, err := service.tasks.Task(taskID)
	if err != nil {
		return Status{}, err
	}
	if !found || task.Branch == "" || task.WorktreePath == "" {
		return Status{}, failures.New(failures.KindInvalidInput, "only a task with a branch and a worktree can merge automatically")
	}
	service.mutex.Lock()
	current := &Status{TaskID: taskID, State: StateWaiting, Blockers: []Blocker{}}
	service.watches[taskID] = current
	status := *current
	service.mutex.Unlock()
	service.saveAndAnnounce(taskID)
	go service.check(taskID)
	return status, nil
}

// Disable stops merging the pull request of a task automatically.
func (service *Service) Disable(taskID string) error {
	service.mutex.Lock()
	delete(service.watches, taskID)
	service.mutex.Unlock()
	service.saveAndAnnounce(taskID)
	return nil
}

// CheckNow checks the pull request of a task without waiting.
func (service *Service) CheckNow(taskID string) error {
	service.mutex.Lock()
	_, exists := service.watches[taskID]
	service.mutex.Unlock()
	if !exists {
		return failures.New(failures.KindNotFound, "this task does not merge automatically")
	}
	go service.check(taskID)
	return nil
}

// Run checks the pull requests to merge every two minutes, until the
// context ends. It is a function rather than a method so that the frontend
// cannot start it.
func Run(ctx context.Context, service *Service) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		for _, taskID := range service.waitingTaskIDs() {
			service.check(taskID)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-service.woken:
		}
	}
}

func (service *Service) wake() {
	select {
	case service.woken <- struct{}{}:
	default:
	}
}

// waitingTaskIDs are the tasks whose pull request may still merge.
func (service *Service) waitingTaskIDs() []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	identifiers := []string{}
	for taskID, current := range service.watches {
		if current.State == StateWaiting || current.State == StateFailed {
			identifiers = append(identifiers, taskID)
		}
	}
	sort.Strings(identifiers)
	return identifiers
}

// check reads the pull request of a task and merges it when it meets the
// rules, one check of a task at a time.
func (service *Service) check(taskID string) {
	service.mutex.Lock()
	stored, exists := service.watches[taskID]
	if !exists || service.checking[taskID] {
		service.mutex.Unlock()
		return
	}
	service.checking[taskID] = true
	current := *stored
	service.mutex.Unlock()
	service.publisher.Publish(domain.EventAutomergeChanged, domain.AutomergeChangedEvent{TaskID: taskID})

	task, found, err := service.tasks.Task(taskID)
	merged := false
	switch {
	case err != nil:
		current.State, current.Problem = StateFailed, err.Error()
	case !found:
		service.finish(taskID, nil)
		return
	default:
		merged = service.examine(&current, task)
	}
	current.CheckedAt = service.now()
	service.finish(taskID, &current)
	if merged {
		service.publisher.Publish(domain.EventAutomergeChanged, domain.AutomergeChangedEvent{
			TaskID: taskID, Merged: true, Title: task.Title, URL: current.PullRequestURL,
		})
	}
}

// examine reads the pull request and merges it when nothing holds it back.
// It reports whether it merged.
func (service *Service) examine(current *Status, task Task) bool {
	pull, err := service.forge.PullRequest(task.ProjectID, task.WorktreePath, task.Branch)
	if err != nil {
		current.State, current.Problem = StateFailed, err.Error()
		return false
	}
	current.Problem = ""
	current.PullRequestURL = pull.URL
	switch pull.State {
	case PullRequestMerged:
		current.State, current.Blockers = StateMerged, []Blocker{}
		return false
	case PullRequestClosed:
		current.State, current.Blockers = StateClosed, []Blocker{}
		return false
	}
	rules := service.Rules()
	current.Blockers = blockersOf(rules, pull)
	current.State = StateWaiting
	if len(current.Blockers) > 0 {
		return false
	}
	err = service.forge.Merge(MergeRequest{
		ProjectID:    task.ProjectID,
		WorktreePath: task.WorktreePath,
		Branch:       task.Branch,
		Number:       pull.Number,
		HeadSHA:      pull.HeadSHA,
		Method:       rules.Method,
		DeleteBranch: rules.DeleteBranch,
	})
	if err != nil {
		current.State, current.Problem = StateFailed, err.Error()
		return false
	}
	current.State = StateMerged
	return true
}

// finish keeps the result of a check, unless the automatic merge was turned
// off meanwhile; a nil status forgets the task.
func (service *Service) finish(taskID string, current *Status) {
	service.mutex.Lock()
	delete(service.checking, taskID)
	if _, stillWatched := service.watches[taskID]; stillWatched {
		if current == nil {
			delete(service.watches, taskID)
		} else {
			service.watches[taskID] = current
		}
	}
	service.mutex.Unlock()
	service.saveAndAnnounce(taskID)
}

func (service *Service) saveAndAnnounce(taskID string) {
	service.saving.Lock()
	defer service.saving.Unlock()
	service.mutex.Lock()
	saved := make([]*Status, 0, len(service.watches))
	for _, current := range service.watches {
		saved = append(saved, current)
	}
	encoded, err := json.Marshal(saved)
	service.mutex.Unlock()
	if err == nil {
		if err := service.settings.Set(watchesKey, string(encoded)); err != nil {
			slog.Error("saving the pull requests to merge", "error", err)
		}
	}
	service.publisher.Publish(domain.EventAutomergeChanged, domain.AutomergeChangedEvent{TaskID: taskID})
}
