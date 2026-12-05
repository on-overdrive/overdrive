package stayawake

import (
	"errors"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

type fakePower struct {
	held, released, sleeps, locks, screensOff int
	keepAwakeErr                              error
}

func (power *fakePower) KeepAwake() (func(), error) {
	if power.keepAwakeErr != nil {
		return nil, power.keepAwakeErr
	}
	power.held++
	return func() { power.released++ }, nil
}
func (power *fakePower) TurnScreenOff() error { power.screensOff++; return nil }
func (power *fakePower) LockScreen() error    { power.locks++; return nil }
func (power *fakePower) Sleep() error         { power.sleeps++; return nil }
func (power *fakePower) Supported() bool      { return true }

type fakeAgents struct{ working int }

func (agents *fakeAgents) Working() int { return agents.working }

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

type fixture struct {
	service *Service
	power   *fakePower
	agents  *fakeAgents
	clock   time.Time
	rests   int
}

func newFixture(settings memorySettings) *fixture {
	fixture := &fixture{power: &fakePower{}, agents: &fakeAgents{}, clock: time.Unix(1_000_000, 0)}
	fixture.service = NewService(fixture.power, fixture.agents, settings, eventbus.New())
	fixture.service.now = func() time.Time { return fixture.clock }
	fixture.service.rest = func() { fixture.rests++ }
	return fixture
}

func TestSleepsOnceEveryAgentStaysDone(t *testing.T) {
	cases := []struct {
		name       string
		options    Options
		steps      []int // working agents at each check, one grace third apart
		wantSleeps int
		wantActive bool
	}{
		{"sleeps after the grace", Options{SleepWhenDone: true}, []int{1, 0, 0, 0, 0}, 1, false},
		{"an agent back at work resets the grace", Options{SleepWhenDone: true}, []int{0, 0, 1, 0, 0}, 0, true},
		{"stays awake without sleep when done", Options{}, []int{0, 0, 0, 0, 0}, 0, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fixture := newFixture(memorySettings{})
			if _, err := fixture.service.Start(testCase.options); err != nil {
				t.Fatal(err)
			}
			for _, working := range testCase.steps {
				fixture.agents.working = working
				fixture.service.check()
				fixture.clock = fixture.clock.Add(sleepGrace / 3)
			}
			if fixture.power.sleeps != testCase.wantSleeps {
				t.Errorf("sleeps = %d, want %d", fixture.power.sleeps, testCase.wantSleeps)
			}
			if active := fixture.service.State().Active; active != testCase.wantActive {
				t.Errorf("active = %v, want %v", active, testCase.wantActive)
			}
			if !testCase.wantActive && fixture.power.released != 1 {
				t.Errorf("the computer was not let sleep before sleeping")
			}
		})
	}
}

func TestStateCountsDownToSleep(t *testing.T) {
	fixture := newFixture(memorySettings{})
	if _, err := fixture.service.Start(Options{SleepWhenDone: true}); err != nil {
		t.Fatal(err)
	}
	fixture.service.check()
	want := fixture.clock.Add(sleepGrace).UnixMilli()
	if sleepsAt := fixture.service.State().SleepsAt; sleepsAt != want {
		t.Fatalf("sleeps at %d, want %d", sleepsAt, want)
	}
	fixture.service.SetOptions(Options{})
	if sleepsAt := fixture.service.State().SleepsAt; sleepsAt != 0 {
		t.Fatalf("still counting down without sleep when done: %d", sleepsAt)
	}
}

func TestLowPowerRestsTheScreen(t *testing.T) {
	fixture := newFixture(memorySettings{})
	rested := make(chan struct{})
	fixture.service.rest = func() {
		if err := fixture.service.RestScreen(); err != nil {
			t.Error(err)
		}
		close(rested)
	}
	if _, err := fixture.service.Start(Options{LowPower: true}); err != nil {
		t.Fatal(err)
	}
	// The rest runs on its own goroutine.
	<-rested
	if fixture.power.locks != 1 || fixture.power.screensOff != 1 {
		t.Fatalf("locks = %d, screens off = %d, want 1 and 1", fixture.power.locks, fixture.power.screensOff)
	}
}

func TestStartingTwiceHoldsTheComputerOnce(t *testing.T) {
	fixture := newFixture(memorySettings{})
	for range 2 {
		if _, err := fixture.service.Start(Options{}); err != nil {
			t.Fatal(err)
		}
	}
	fixture.service.Stop()
	if fixture.power.held != 1 || fixture.power.released != 1 {
		t.Fatalf("held = %d, released = %d, want 1 and 1", fixture.power.held, fixture.power.released)
	}
}

func TestAFailureToStayAwakeLeavesItOff(t *testing.T) {
	fixture := newFixture(memorySettings{})
	fixture.power.keepAwakeErr = errors.New("no caffeinate")
	if _, err := fixture.service.Start(Options{}); err == nil {
		t.Fatal("no error")
	}
	if fixture.service.State().Active {
		t.Fatal("active without holding the computer")
	}
}

func TestRemembersTheOptions(t *testing.T) {
	settings := memorySettings{}
	fixture := newFixture(settings)
	if _, err := fixture.service.Start(Options{LowPower: true}); err != nil {
		t.Fatal(err)
	}
	again := newFixture(settings)
	if options := again.service.State().Options; options != (Options{LowPower: true}) {
		t.Fatalf("options = %+v", options)
	}
	if options := newFixture(memorySettings{}).service.State().Options; !options.SleepWhenDone {
		t.Fatal("sleep when done is not on at first")
	}
}
