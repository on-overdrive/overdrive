package teams

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// deliveryInterval is how often a message an agent could not take yet is
	// sent again.
	deliveryInterval = 5 * time.Second
	// reportDelay lets an agent save its last message, and start again by
	// itself, before its lead hears that its turn ended.
	reportDelay = 2 * time.Second
	// maximumReportLength bounds what a report quotes: the lead can read the
	// rest with `task read`.
	maximumReportLength = 2000
	maximumSignalLength = 4000
)

// The chat recognises these words: see relayed-message.ts.
const messageHeader = "A message from Overdrive about your team, not from the user:\n\n"

var signalName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// Coordinator carries the signals and the reports between the agents of the
// teams.
type Coordinator struct {
	repository  *Repository
	tasks       Tasks
	agents      Agents
	publisher   Publisher
	now         func() time.Time
	reportDelay time.Duration
	woken       chan struct{}

	// signalling keeps a signal from being raised between the moment an agent
	// looks for it and the moment it counts as waiting.
	signalling sync.Mutex
	// delivering keeps a message from being delivered twice.
	delivering sync.Mutex
	mutex      sync.Mutex
	// reported is the last thing told to the lead of each task.
	reported map[string]string
	// shared are the tasks whose agents may have to hear about each other.
	shared map[string]bool
	// introduced is the last request each agent knows of each neighbour. Only
	// Run touches it.
	introduced map[string]string
}

// NewCoordinator returns a coordinator; Run delivers its messages.
func NewCoordinator(repository *Repository, tasks Tasks, agents Agents, publisher Publisher) *Coordinator {
	return &Coordinator{
		repository:  repository,
		tasks:       tasks,
		agents:      agents,
		publisher:   publisher,
		now:         time.Now,
		reportDelay: reportDelay,
		woken:       make(chan struct{}, 1),
		reported:    map[string]string{},
		shared:      map[string]bool{},
		introduced:  map[string]string{},
	}
}

// Team returns the team of a task: its members, what they wait for and the
// signals raised.
func (coordinator *Coordinator) Team(taskID string) (domain.Team, error) {
	members, err := coordinator.membersOf(taskID)
	if err != nil {
		return domain.Team{}, err
	}
	team := domain.Team{LeadTaskID: members[0].ID, Members: make([]domain.TeamMember, len(members))}
	waits, err := coordinator.repository.waits(team.LeadTaskID)
	if err != nil {
		return domain.Team{}, err
	}
	for index, member := range members {
		team.Members[index] = domain.TeamMember{
			TaskID: member.ID, Title: member.Title, Project: coordinator.tasks.ProjectName(member.ProjectID),
			Branch: member.Branch, WorktreePath: member.WorktreePath, Status: member.Status,
			Lead: member.ID == team.LeadTaskID, WaitsFor: waits[member.ID],
		}
	}
	team.Signals, err = coordinator.repository.signals(team.LeadTaskID)
	return team, err
}

// membersOf returns the tasks of the team of a task, the lead first.
func (coordinator *Coordinator) membersOf(taskID string) ([]domain.Task, error) {
	task, err := coordinator.tasks.Find(taskID)
	if err != nil {
		return nil, err
	}
	listed, err := coordinator.tasks.List()
	if err != nil {
		return nil, err
	}
	teamID := task.TeamID()
	members := slices.DeleteFunc(slices.Clone(listed), func(candidate domain.Task) bool { return candidate.TeamID() != teamID })
	if len(members) < 2 {
		return nil, failures.New(failures.KindConflict, "this task has no team: create one first, with `task create`")
	}
	slices.SortStableFunc(members, func(first, second domain.Task) int {
		if (first.ID == teamID) != (second.ID == teamID) {
			if first.ID == teamID {
				return -1
			}
			return 1
		}
		return cmp.Compare(first.CreatedAt.UnixNano(), second.CreatedAt.UnixNano())
	})
	return members, nil
}

// Raise records a signal of the team of a task and tells the agents that
// wait for it. Raising it again replaces it.
func (coordinator *Coordinator) Raise(taskID string, name string, text string, failed bool) (domain.TeamSignal, error) {
	name, err := checkedSignalName(name)
	if err != nil {
		return domain.TeamSignal{}, err
	}
	members, err := coordinator.membersOf(taskID)
	if err != nil {
		return domain.TeamSignal{}, err
	}
	teamID := members[0].ID
	signal := domain.TeamSignal{
		Name: name, Failed: failed, Message: clipped(text, maximumSignalLength), FromTaskID: taskID, RaisedAt: coordinator.now(),
	}

	coordinator.signalling.Lock()
	defer coordinator.signalling.Unlock()
	if err := coordinator.repository.saveSignal(teamID, signal); err != nil {
		return signal, err
	}
	waiting, err := coordinator.repository.waiting(teamID, name)
	if err != nil {
		return signal, err
	}
	sender := members[slices.IndexFunc(members, func(member domain.Task) bool { return member.ID == taskID })]
	for _, recipient := range waiting {
		if err := coordinator.queue(recipient, "signal:"+name, coordinator.signalText(signal, sender)); err != nil {
			return signal, err
		}
		if err := coordinator.repository.removeWait(teamID, name, recipient.TaskID); err != nil {
			return signal, err
		}
	}
	coordinator.wake()
	return signal, nil
}

func (coordinator *Coordinator) signalText(signal domain.TeamSignal, sender domain.Task) string {
	outcome := "is ready"
	if signal.Failed {
		outcome = "failed"
	}
	text := fmt.Sprintf("The signal `%s` you waited for %s, says %s.", signal.Name, outcome, coordinator.describe(sender))
	if signal.Message != "" {
		text += "\n\n" + signal.Message
	}
	return text
}

// Wait returns a signal already raised or, without one, has the agent in the
// terminal of the task told once it is. With next, a signal raised before does
// not count.
func (coordinator *Coordinator) Wait(taskID string, terminalID string, name string, next bool) (domain.TeamSignalWait, error) {
	name, err := checkedSignalName(name)
	if err != nil {
		return domain.TeamSignalWait{}, err
	}
	members, err := coordinator.membersOf(taskID)
	if err != nil {
		return domain.TeamSignalWait{}, err
	}
	teamID := members[0].ID

	coordinator.signalling.Lock()
	defer coordinator.signalling.Unlock()
	if !next {
		signal, err := coordinator.repository.findSignal(teamID, name)
		if err != nil || signal != nil {
			return domain.TeamSignalWait{Signal: signal}, err
		}
	}
	waiting := Recipient{TaskID: taskID, TerminalID: terminalID}
	if !coordinator.agents.CanBeTold(waiting) {
		return domain.TeamSignalWait{}, nil
	}
	return domain.TeamSignalWait{WillBeTold: true}, coordinator.repository.addWait(teamID, name, waiting)
}

// ObserveAgentStatus tells the lead of a task when the agent of the task ends
// its turn or fails, and the agents of a folder about the one that starts
// working there. It returns at once.
func (coordinator *Coordinator) ObserveAgentStatus(change domain.AgentStatusChangedEvent) {
	if change.Status == domain.TaskStatusRunning {
		coordinator.observeNeighbours(change.TaskID)
		return
	}
	if change.TerminalID != domain.AgentTerminalID(change.TaskID) ||
		(change.Status != domain.TaskStatusCompleted && change.Status != domain.TaskStatusFailed) {
		return
	}
	time.AfterFunc(coordinator.reportDelay, func() {
		if err := coordinator.report(change.TaskID, change.Status); err != nil {
			slog.Error("reporting to the lead of a task", "task", change.TaskID, "error", err)
		}
	})
}

func (coordinator *Coordinator) report(taskID string, status domain.TaskStatus) error {
	task, err := coordinator.tasks.Find(taskID)
	if failures.Is(err, failures.KindNotFound) {
		return nil
	}
	if err != nil || task.LeadTaskID == "" || coordinator.agents.Working(taskID) {
		return err
	}
	said := coordinator.agents.LastMessage(taskID)
	if !coordinator.isNews(taskID, status, said) {
		return nil
	}
	outcome := "ended its turn"
	if status == domain.TaskStatusFailed {
		outcome = "stopped on an error"
	}
	text := coordinator.describe(task) + " " + outcome + "."
	waits, err := coordinator.repository.waits(task.LeadTaskID)
	if err != nil {
		return err
	}
	if names := waits[taskID]; len(names) > 0 {
		text += " It goes on once these signals are raised: " + strings.Join(names, ", ") + "."
	}
	if said.Text != "" {
		text += " Its last message:\n\n" + clipped(said.Text, maximumReportLength)
	}
	lead := Recipient{TaskID: task.LeadTaskID, TerminalID: task.LeadTerminalID}
	if err := coordinator.queue(lead, "report:"+taskID, text); err != nil {
		return err
	}
	coordinator.wake()
	return nil
}

// isNews reports whether the lead has not heard this yet: an agent may end
// its turn twice on the same message, as when its conversation is compacted.
func (coordinator *Coordinator) isNews(taskID string, status domain.TaskStatus, said SaidMessage) bool {
	if said.Time == "" {
		return true
	}
	key := string(status) + " " + said.Time
	coordinator.mutex.Lock()
	defer coordinator.mutex.Unlock()
	if coordinator.reported[taskID] == key {
		return false
	}
	coordinator.reported[taskID] = key
	return true
}

func (coordinator *Coordinator) describe(task domain.Task) string {
	return fmt.Sprintf("the agent of the task %q, in the project %s", task.Title, coordinator.tasks.ProjectName(task.ProjectID))
}

func (coordinator *Coordinator) queue(recipient Recipient, subject string, content string) error {
	return coordinator.repository.queue(message{ID: domain.NewIdentifier(), Recipient: recipient, Subject: subject, Content: content}, coordinator.now())
}

func (coordinator *Coordinator) wake() {
	select {
	case coordinator.woken <- struct{}{}:
	default:
	}
}

// Run delivers the messages until the context ends.
func (coordinator *Coordinator) Run(ctx context.Context) {
	ticker := time.NewTicker(deliveryInterval)
	defer ticker.Stop()
	for {
		if err := coordinator.deliver(); err != nil && ctx.Err() == nil {
			slog.Error("delivering the team messages", "error", err)
		}
		coordinator.introduce()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-coordinator.woken:
		}
	}
}

// deliver gives each agent the messages kept for it, as one, and keeps those
// it cannot take yet.
func (coordinator *Coordinator) deliver() error {
	coordinator.delivering.Lock()
	defer coordinator.delivering.Unlock()
	queued, err := coordinator.repository.queued()
	if err != nil {
		return err
	}
	byRecipient := map[Recipient][]message{}
	for _, current := range queued {
		byRecipient[current.Recipient] = append(byRecipient[current.Recipient], current)
	}
	for recipient, messages := range byRecipient {
		contents := make([]string, len(messages))
		for index, current := range messages {
			contents[index] = capitalised(current.Content)
		}
		delivered, err := coordinator.agents.Tell(recipient, messageHeader+strings.Join(contents, "\n\n---\n\n"))
		if err != nil {
			slog.Warn("telling an agent about its team", "task", recipient.TaskID, "error", err)
			continue
		}
		if !delivered {
			continue
		}
		for _, current := range messages {
			if err := coordinator.repository.removeMessage(current.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkedSignalName(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if !signalName.MatchString(name) {
		return "", failures.New(failures.KindInvalidInput, "a signal has a short name of letters, digits, dots and dashes, such as client-generated")
	}
	return name, nil
}

func clipped(text string, maximumLength int) string {
	text = strings.TrimSpace(text)
	if characters := []rune(text); len(characters) > maximumLength {
		return string(characters[:maximumLength]) + " […]"
	}
	return text
}

func capitalised(text string) string {
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + text[1:]
}
