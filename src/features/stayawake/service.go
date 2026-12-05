package stayawake

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

const (
	optionsKey = "stayAwake.options"
	// sleepGrace is how long every agent must stay done before the computer
	// sleeps: an agent between two turns, or a user typing an answer, does
	// not count as done.
	sleepGrace = 2 * time.Minute
	// checkInterval is how often the agents are counted.
	checkInterval = 10 * time.Second
	// restDelay leaves the user the time to see the cup before the screen
	// turns off.
	restDelay = 2 * time.Second
)

// Service keeps the computer awake on demand.
type Service struct {
	power     Power
	agents    Agents
	settings  Settings
	publisher eventbus.Publisher
	now       func() time.Time
	// rest turns the screen off and locks the session; tests replace it.
	rest func()

	mutex         sync.Mutex
	release       func()
	options       Options
	workingAgents int
	// doneSince is when every agent was last found done, zero while one works.
	doneSince time.Time
}

// NewService returns a service keeping the computer awake through power.
func NewService(power Power, agents Agents, settings Settings, publisher eventbus.Publisher) *Service {
	service := &Service{power: power, agents: agents, settings: settings, publisher: publisher, now: time.Now}
	service.rest = func() {
		time.Sleep(restDelay)
		if err := service.RestScreen(); err != nil {
			slog.Error("resting the screen", "error", err)
		}
	}
	service.options = service.savedOptions()
	return service
}

// State tells whether the computer stays awake.
func (service *Service) State() State {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.stateLocked()
}

func (service *Service) stateLocked() State {
	state := State{
		Active:        service.release != nil,
		Supported:     service.power.Supported(),
		Options:       service.options,
		WorkingAgents: service.workingAgents,
	}
	if state.Active && service.options.SleepWhenDone && !service.doneSince.IsZero() {
		state.SleepsAt = service.doneSince.Add(sleepGrace).UnixMilli()
	}
	return state
}

// Start keeps the computer awake with the options, which are remembered for
// next time; it only changes the options when the computer already stays
// awake. In low power, the screen then turns off and the session locks.
func (service *Service) Start(options Options) (State, error) {
	service.mutex.Lock()
	if service.release == nil {
		release, err := service.power.KeepAwake()
		if err != nil {
			service.mutex.Unlock()
			return State{}, fmt.Errorf("keeping the computer awake: %w", err)
		}
		service.release = release
		service.doneSince = time.Time{}
		service.workingAgents = service.agents.Working()
	}
	service.options = options
	state := service.stateLocked()
	service.mutex.Unlock()

	service.saveOptions(options)
	service.announce()
	if options.LowPower {
		go service.rest()
	}
	return state, nil
}

// Stop lets the computer sleep again.
func (service *Service) Stop() State {
	service.mutex.Lock()
	service.stopLocked()
	state := service.stateLocked()
	service.mutex.Unlock()
	service.announce()
	return state
}

func (service *Service) stopLocked() {
	if service.release != nil {
		service.release()
		service.release = nil
	}
	service.doneSince = time.Time{}
}

// SetOptions changes the options, kept for the next time when the computer
// does not stay awake.
func (service *Service) SetOptions(options Options) State {
	service.mutex.Lock()
	service.options = options
	if !options.SleepWhenDone {
		service.doneSince = time.Time{}
	}
	state := service.stateLocked()
	service.mutex.Unlock()
	service.saveOptions(options)
	service.announce()
	return state
}

// RestScreen locks the session and turns the screen off. The screen still
// turns off when the session cannot lock.
func (service *Service) RestScreen() error {
	lockErr := service.power.LockScreen()
	if lockErr != nil {
		slog.Warn("locking the screen", "error", lockErr)
	}
	if err := service.power.TurnScreenOff(); err != nil {
		return fmt.Errorf("turning the screen off: %w", err)
	}
	return nil
}

// check counts the agents at work and, once all of them stayed done for the
// grace period, lets the computer sleep and puts it to sleep.
func (service *Service) check() {
	working := service.agents.Working()
	service.mutex.Lock()
	if service.release == nil {
		service.workingAgents = working
		service.mutex.Unlock()
		return
	}
	changed := working != service.workingAgents
	service.workingAgents = working
	sleep := false
	switch {
	case !service.options.SleepWhenDone || working > 0:
		changed = changed || !service.doneSince.IsZero()
		service.doneSince = time.Time{}
	case service.doneSince.IsZero():
		service.doneSince = service.now()
		changed = true
	case service.now().Sub(service.doneSince) >= sleepGrace:
		service.stopLocked()
		sleep = true
		changed = true
	}
	service.mutex.Unlock()

	if changed {
		service.announce()
	}
	if sleep {
		if err := service.power.Sleep(); err != nil {
			slog.Error("putting the computer to sleep", "error", err)
		}
	}
}

// Shutdown lets the computer sleep again as the application quits. It is a
// function, not a method of Service, so the frontend cannot call it.
func Shutdown(service *Service) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.stopLocked()
}

func (service *Service) announce() {
	service.publisher.Publish(domain.EventStayAwakeChanged, domain.StayAwakeChangedEvent{})
}

func (service *Service) savedOptions() Options {
	options := Options{SleepWhenDone: true}
	value, found, err := service.settings.Get(optionsKey)
	if err != nil || !found {
		return options
	}
	if err := json.Unmarshal([]byte(value), &options); err != nil {
		slog.Warn("reading the stay awake options", "error", err)
	}
	return options
}

func (service *Service) saveOptions(options Options) {
	value, err := json.Marshal(options)
	if err == nil {
		err = service.settings.Set(optionsKey, string(value))
	}
	if err != nil {
		slog.Error("saving the stay awake options", "error", err)
	}
}

// Watch counts the agents at work until the context ends. It is a function,
// not a method of Service, so the frontend cannot call it.
func Watch(ctx context.Context, service *Service) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.check()
		}
	}
}
