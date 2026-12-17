package usage

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	budgetSettingKey = "usage.budgets"
	// budgetCheckInterval is how far an agent can go past its budget before
	// it is noticed.
	budgetCheckInterval = 30 * time.Second
)

// BudgetSettings bound what agents spend, in dollars at the API prices.
type BudgetSettings struct {
	// Unattended bounds each run of a scheduled task, or of a bot on its own;
	// zero sets no budget.
	Unattended float64 `json:"unattended"`
	// StopUnattended stops such a run at its budget, rather than only warn.
	StopUnattended bool `json:"stopUnattended"`
	// Task warns each time a task spends this much more; zero never does.
	Task float64 `json:"task"`
}

// RunningAgent is a Claude Code agent at work in Overdrive.
type RunningAgent struct {
	TaskID       string
	TerminalID   string
	Conversation string
	StartedAt    time.Time
	// Unattended tells an agent started without the user.
	Unattended bool
	// Main tells the workspace of a project folder or of a bot, whose
	// conversations have nothing to do with each other.
	Main bool
}

// Agents lists the Claude Code agents Overdrive runs, and stops them.
type Agents interface {
	RunningAgents() []RunningAgent
	Stop(terminalID string) error
}

// budgetWatch remembers the budgets announced.
type budgetWatch struct {
	agents Agents
	costs  conversationCosts
	// runs holds, by terminal, the start of the run announced last.
	runs map[string]time.Time
	// multiples holds, by task or conversation, how many times its budget it
	// had spent when announced last.
	multiples map[string]int
}

// BudgetSettings returns what bounds the spending of the agents.
func (service *Service) BudgetSettings() BudgetSettings {
	settings := BudgetSettings{StopUnattended: true}
	if service.tracker.settings == nil {
		return settings
	}
	if value, found, err := service.tracker.settings.Get(budgetSettingKey); err == nil && found {
		_ = json.Unmarshal([]byte(value), &settings)
	}
	return settings
}

// SetBudgetSettings stores what bounds the spending of the agents.
func (service *Service) SetBudgetSettings(settings BudgetSettings) error {
	if settings.Unattended < 0 || settings.Task < 0 {
		return failures.New(failures.KindInvalidInput, "a budget is a positive amount")
	}
	if service.tracker.settings == nil {
		return nil
	}
	encoded, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return service.tracker.settings.Set(budgetSettingKey, string(encoded))
}

// WatchBudgets warns when an agent reaches its budget, or stops it, until the
// context ends.
func WatchBudgets(ctx context.Context, service *Service, agents Agents) {
	watch := newBudgetWatch(service, agents)
	ticker := time.NewTicker(budgetCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			watch.check(service)
		}
	}
}

func newBudgetWatch(service *Service, agents Agents) *budgetWatch {
	return &budgetWatch{
		agents:    agents,
		costs:     conversationCosts{projectsDirectory: service.tracker.projectsDirectory},
		runs:      map[string]time.Time{},
		multiples: map[string]int{},
	}
}

func (watch *budgetWatch) check(service *Service) {
	settings := service.BudgetSettings()
	if settings.Unattended <= 0 && settings.Task <= 0 {
		return
	}
	read := map[string]bool{}
	checked := map[string]bool{}
	for _, agent := range watch.agents.RunningAgents() {
		if agent.Conversation == "" {
			continue
		}
		read[agent.Conversation] = true
		if agent.Unattended {
			if settings.Unattended > 0 {
				watch.checkRun(service, agent, settings)
			}
			continue
		}
		if settings.Task <= 0 {
			continue
		}
		subject, conversations := agent.TaskID, []string{agent.Conversation}
		if agent.Main {
			subject = agent.Conversation
		} else if service.ledger != nil {
			others, err := service.ledger.conversationsOf(agent.TaskID)
			if err != nil {
				slog.Error("reading what a task spent", "error", err)
				continue
			}
			conversations = append(conversations, others...)
		}
		// Several agents of a task share its budget.
		if checked[subject] {
			continue
		}
		checked[subject] = true
		for _, conversation := range conversations {
			read[conversation] = true
		}
		watch.checkTask(service, agent, subject, conversations, settings.Task)
	}
	watch.costs.keepOnly(read)
}

// checkRun bounds one run of an agent that works without the user.
func (watch *budgetWatch) checkRun(service *Service, agent RunningAgent, settings BudgetSettings) {
	if watch.runs[agent.TerminalID].Equal(agent.StartedAt) {
		return
	}
	spent := watch.costs.since([]string{agent.Conversation}, agent.StartedAt)
	if spent < settings.Unattended {
		return
	}
	stopped := false
	if settings.StopUnattended {
		if err := watch.agents.Stop(agent.TerminalID); err != nil {
			// It is tried again at the next check.
			slog.Error("stopping an agent at its budget", "error", err)
			return
		}
		stopped = true
	}
	watch.runs[agent.TerminalID] = agent.StartedAt
	service.announceBudget(agent, spent, settings.Unattended, stopped)
}

// checkTask warns each time a task spends its budget once more.
func (watch *budgetWatch) checkTask(service *Service, agent RunningAgent, subject string, conversations []string, budget float64) {
	spent := watch.costs.since(conversations, time.Time{})
	multiple := int(spent / budget)
	known, seen := watch.multiples[subject]
	if !seen {
		// What was spent before the agent started was announced then.
		known = int((spent - watch.costs.since(conversations, agent.StartedAt)) / budget)
	}
	watch.multiples[subject] = multiple
	if multiple > known {
		service.announceBudget(agent, spent, budget, false)
	}
}

func (service *Service) announceBudget(agent RunningAgent, spent float64, budget float64, stopped bool) {
	title, project := "", ""
	if service.taskTitles != nil {
		title = service.taskTitles.TaskTitle(agent.TaskID)
		project = service.taskTitles.TaskProject(agent.TaskID)
	}
	service.tracker.publisher.Publish(domain.EventBudgetReached, domain.BudgetReachedEvent{
		TaskID: agent.TaskID, TerminalID: agent.TerminalID, Title: title, Project: project,
		Spent: spent, Budget: budget, Stopped: stopped,
	})
}
