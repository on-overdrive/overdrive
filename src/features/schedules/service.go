package schedules

import (
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// Service manages the schedules for the frontend and runs the due ones.
type Service struct {
	repository *Repository
	tasks      TaskStarter
	agents     AgentCatalog
	gate       WorkGate
	publisher  eventbus.Publisher
	now        func() time.Time

	// mutex keeps an edit and a run of the same schedule from overlapping.
	mutex sync.Mutex
}

// NewService returns the schedules service. A due run waits while the gate
// holds it back; a nil gate never does.
func NewService(repository *Repository, tasks TaskStarter, agents AgentCatalog, gate WorkGate, publisher eventbus.Publisher) *Service {
	return &Service{repository: repository, tasks: tasks, agents: agents, gate: gate, publisher: publisher, now: time.Now}
}

// List returns every schedule, oldest first.
func (service *Service) List() ([]Schedule, error) {
	return service.repository.List()
}

// Save creates the schedule, when it has no identifier, or replaces it. A
// saved schedule is enabled and keeps the outcome of its last run.
func (service *Service) Save(schedule Schedule) (Schedule, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	schedule.Title = strings.TrimSpace(schedule.Title)
	schedule.Prompt = strings.TrimSpace(schedule.Prompt)
	if err := schedule.validate(); err != nil {
		return Schedule{}, err
	}
	if !service.agents.SupportsPrompt(schedule.ProviderIdentifier) {
		return Schedule{}, invalid("choose an agent that accepts a prompt; a custom agent needs {prompt} in its command")
	}
	if schedule.ID == "" {
		schedule.ID, schedule.CreatedAt = domain.NewIdentifier(), service.now()
		schedule.LastRunAt, schedule.LastTaskID, schedule.LastError = nil, "", ""
	} else {
		existing, err := service.repository.Find(schedule.ID)
		if err != nil {
			return Schedule{}, err
		}
		schedule.CreatedAt = existing.CreatedAt
		schedule.LastRunAt, schedule.LastTaskID, schedule.LastError = existing.LastRunAt, existing.LastTaskID, existing.LastError
	}
	if err := service.enable(&schedule); err != nil {
		return Schedule{}, err
	}
	return schedule, service.store(schedule)
}

// SetEnabled pauses or resumes a schedule. Resuming skips the runs that fell
// while it was paused.
func (service *Service) SetEnabled(id string, enabled bool) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	schedule, err := service.repository.Find(id)
	if err != nil {
		return err
	}
	if enabled {
		if err := service.enable(&schedule); err != nil {
			return err
		}
	} else {
		schedule.Enabled, schedule.NextRunAt = false, nil
	}
	return service.store(schedule)
}

// Delete forgets a schedule. The tasks it created stay.
func (service *Service) Delete(id string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if err := service.repository.Delete(id); err != nil {
		return err
	}
	service.publishChange()
	return nil
}

// RunNow creates the task of a schedule right away, leaving its next run as
// planned.
func (service *Service) RunNow(id string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	schedule, err := service.repository.Find(id)
	if err != nil {
		return err
	}
	return service.run(schedule)
}

func (service *Service) enable(schedule *Schedule) error {
	next, found := schedule.Recurrence.Next(service.now())
	if !found {
		return invalid("choose a date and time in the future")
	}
	schedule.Enabled, schedule.NextRunAt = true, &next
	return nil
}

// runDue runs each due schedule once, however many runs it missed. The next
// run is saved first, so a crash never repeats a run.
func (service *Service) runDue() error {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	schedules, err := service.repository.List()
	if err != nil {
		return err
	}
	now := service.now()
	for _, schedule := range schedules {
		if !schedule.Enabled || schedule.NextRunAt == nil || schedule.NextRunAt.After(now) {
			continue
		}
		// A run held back stays due, and runs once the gate opens.
		if reason, paused := service.paused(schedule); paused {
			if held := "Held back while " + reason; schedule.LastError != held {
				schedule.LastError = held
				if err := service.store(schedule); err != nil {
					return err
				}
			}
			continue
		}
		if next, found := schedule.Recurrence.Next(now); found {
			schedule.NextRunAt = &next
		} else {
			schedule.Enabled, schedule.NextRunAt = false, nil
		}
		if err := service.repository.Save(schedule); err != nil {
			return err
		}
		if err := service.run(schedule); err != nil {
			return err
		}
	}
	return nil
}

// run creates the task and records the outcome; a task that cannot be created
// is reported on the schedule.
func (service *Service) run(schedule Schedule) error {
	ranAt := service.now()
	taskID, err := service.tasks.StartTask(TaskRequest{
		ScheduleID:               schedule.ID,
		ProjectID:                schedule.ProjectID,
		Title:                    schedule.Title,
		ProviderIdentifier:       schedule.ProviderIdentifier,
		ContextProfileIdentifier: schedule.ContextProfileIdentifier,
		Prompt:                   schedule.Prompt,
	})
	schedule.LastRunAt, schedule.LastTaskID, schedule.LastError = &ranAt, taskID, ""
	if err != nil {
		schedule.LastError = err.Error()
	}
	return service.store(schedule)
}

func (service *Service) paused(schedule Schedule) (string, bool) {
	if service.gate == nil {
		return "", false
	}
	return service.gate.Paused(schedule.ProviderIdentifier)
}

func (service *Service) store(schedule Schedule) error {
	if err := service.repository.Save(schedule); err != nil {
		return err
	}
	service.publishChange()
	return nil
}

func (service *Service) publishChange() {
	service.publisher.Publish(domain.EventSchedulesChanged, domain.SchedulesChangedEvent{})
}
