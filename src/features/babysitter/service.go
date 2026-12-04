package babysitter

import (
	"context"
	"encoding/json"
	"log/slog"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	watchesKey  = "babysitter.watches"
	intervalKey = "babysitter.intervalMinutes"
	// tickInterval is how often the watches are looked at: an instruction
	// waiting for its agent goes out within a minute of the agent being free.
	tickInterval = time.Minute
	// promptCooldown leaves an agent told something the time to start on it
	// before the pull request is looked at again.
	promptCooldown = 3 * time.Minute
)

// Service babysits the pull requests of the tasks the user chose.
type Service struct {
	tasks     TaskSource
	forge     Forge
	agents    Agents
	settings  SettingsStore
	publisher eventbus.Publisher
	now       func() time.Time
	rebase    func(worktreePath string, branch string, base string) (rebaseResult, error)
	headTime  func(worktreePath string, sha string) (time.Time, error)

	// saving orders the saves, so an older list never overwrites a newer one.
	saving   sync.Mutex
	mutex    sync.Mutex
	watches  map[string]*watch
	checking map[string]bool
	woken    chan struct{}
}

// NewService returns the babysitter, with the watches kept from the last
// launch.
func NewService(tasks TaskSource, forge Forge, agents Agents, settings SettingsStore, publisher eventbus.Publisher) *Service {
	service := &Service{
		tasks:     tasks,
		forge:     forge,
		agents:    agents,
		settings:  settings,
		publisher: publisher,
		now:       time.Now,
		rebase:    rebaseOntoBase,
		headTime:  commitTime,
		watches:   map[string]*watch{},
		checking:  map[string]bool{},
		woken:     make(chan struct{}, 1),
	}
	if value, found, err := settings.Get(watchesKey); err == nil && found {
		var saved []*watch
		if json.Unmarshal([]byte(value), &saved) == nil {
			for _, current := range saved {
				service.watches[current.TaskID] = current
			}
		}
	}
	return service
}

// Statuses returns the babysitting of every task babysat.
func (service *Service) Statuses() []Status {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	statuses := make([]Status, 0, len(service.watches))
	for taskID, current := range service.watches {
		statuses = append(statuses, current.status(service.checking[taskID]))
	}
	sort.Slice(statuses, func(left, right int) bool { return statuses[left].TaskID < statuses[right].TaskID })
	return statuses
}

// Babysit starts babysitting the pull request of a task, and checks it at
// once.
func (service *Service) Babysit(taskID string) (Status, error) {
	task, found, err := service.tasks.Task(taskID)
	if err != nil {
		return Status{}, err
	}
	if !found || task.Branch == "" || task.WorktreePath == "" {
		return Status{}, failures.New(failures.KindInvalidInput, "only a task with a branch and a worktree can be babysat")
	}
	service.mutex.Lock()
	current, exists := service.watches[taskID]
	if !exists {
		current = &watch{TaskID: taskID, State: "Starting"}
		current.record(service.now(), EntryInfo, "Babysitting started")
		service.watches[taskID] = current
	}
	status := current.status(service.checking[taskID])
	service.mutex.Unlock()
	service.saveAndAnnounce(taskID)
	go service.check(taskID, true)
	return status, nil
}

// Stop stops babysitting the pull request of a task.
func (service *Service) Stop(taskID string) error {
	service.mutex.Lock()
	delete(service.watches, taskID)
	service.mutex.Unlock()
	service.saveAndAnnounce(taskID)
	return nil
}

// CheckNow checks the pull request of a babysat task without waiting for
// the next check.
func (service *Service) CheckNow(taskID string) error {
	service.mutex.Lock()
	_, exists := service.watches[taskID]
	service.mutex.Unlock()
	if !exists {
		return failures.New(failures.KindNotFound, "this task is not babysat")
	}
	go service.check(taskID, true)
	return nil
}

// Settings returns how often the pull requests are checked.
func (service *Service) Settings() Settings {
	settings := Settings{IntervalMinutes: defaultIntervalMinutes}
	if value, found, err := service.settings.Get(intervalKey); err == nil && found {
		if minutes, err := strconv.Atoi(value); err == nil {
			settings.IntervalMinutes = min(max(minutes, minimumIntervalMinutes), maximumIntervalMinutes)
		}
	}
	return settings
}

// SetSettings changes how often the pull requests are checked.
func (service *Service) SetSettings(settings Settings) error {
	minutes := min(max(settings.IntervalMinutes, minimumIntervalMinutes), maximumIntervalMinutes)
	if err := service.settings.Set(intervalKey, strconv.Itoa(minutes)); err != nil {
		return err
	}
	select {
	case service.woken <- struct{}{}:
	default:
	}
	return nil
}

// Run looks at the babysat pull requests every minute, checking each one at
// the chosen interval, until the context ends. It is a function rather than
// a method so that the frontend cannot start it.
func Run(ctx context.Context, service *Service) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		for _, taskID := range service.taskIDs() {
			service.check(taskID, false)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-service.woken:
		}
	}
}

func (service *Service) taskIDs() []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	identifiers := make([]string, 0, len(service.watches))
	for taskID := range service.watches {
		identifiers = append(identifiers, taskID)
	}
	sort.Strings(identifiers)
	return identifiers
}

// check examines a copy of the watch, one check of a task at a time, and
// keeps the result unless the babysitting stopped meanwhile.
func (service *Service) check(taskID string, forced bool) {
	service.mutex.Lock()
	stored, exists := service.watches[taskID]
	if !exists || service.checking[taskID] {
		service.mutex.Unlock()
		return
	}
	service.checking[taskID] = true
	current := *stored
	current.HandledFeedback = append([]string{}, stored.HandledFeedback...)
	current.Entries = append([]Entry{}, stored.Entries...)
	service.mutex.Unlock()
	if forced {
		service.publisher.Publish(domain.EventBabysitterChanged, domain.BabysitterChangedEvent{TaskID: taskID})
	}

	before, _ := json.Marshal(current)
	keep := service.examine(&current, forced)
	after, _ := json.Marshal(current)

	service.mutex.Lock()
	delete(service.checking, taskID)
	_, stillWatched := service.watches[taskID]
	switch {
	case !stillWatched:
	case !keep:
		delete(service.watches, taskID)
	default:
		service.watches[taskID] = &current
	}
	service.mutex.Unlock()
	if !keep || string(before) != string(after) {
		service.saveAndAnnounce(taskID)
	}
}

func (service *Service) saveAndAnnounce(taskID string) {
	service.saving.Lock()
	defer service.saving.Unlock()
	service.mutex.Lock()
	saved := make([]*watch, 0, len(service.watches))
	for _, current := range service.watches {
		saved = append(saved, current)
	}
	encoded, err := json.Marshal(saved)
	service.mutex.Unlock()
	if err == nil {
		if err := service.settings.Set(watchesKey, string(encoded)); err != nil {
			slog.Error("saving the babysat pull requests", "error", err)
		}
	}
	service.publisher.Publish(domain.EventBabysitterChanged, domain.BabysitterChangedEvent{TaskID: taskID})
}
