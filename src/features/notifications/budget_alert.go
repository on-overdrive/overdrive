package notifications

import (
	"fmt"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Titles of the notifications of a budget; the frontend translates them.
const (
	budgetReachedTitle = "Budget reached"
	budgetStoppedTitle = "Agent stopped at its budget"
)

// announceBudgetReached tells that an agent spent its budget, and whether it
// was stopped; in front, the window shows it itself.
func (notifier *Notifier) announceBudgetReached(reached domain.BudgetReachedEvent) {
	if !notifier.kindEnabled(EntryKindUsage) {
		return
	}
	native, _, ok := notifier.prepare(reached.TaskID)
	if !ok {
		return
	}
	title := budgetReachedTitle
	if reached.Stopped {
		title = budgetStoppedTitle
	}
	body := budgetBody(reached)
	notifier.record(Entry{Kind: EntryKindUsage, Title: title, Body: body, TaskID: reached.TaskID})
	if native == nil || notifier.inFront() {
		return
	}
	notifier.sendWithSound(native, momentUsage, notifications.NotificationOptions{
		ID:    "budget-" + reached.TerminalID,
		Title: title,
		Body:  body,
		Data:  map[string]interface{}{notificationTaskData: reached.TaskID},
	})
}

// budgetBody gives the task and the amounts, in figures that need no
// translation: "shop / Fix the login · $5.20 / $5.00".
func budgetBody(reached domain.BudgetReachedEvent) string {
	amounts := fmt.Sprintf("$%.2f / $%.2f", reached.Spent, reached.Budget)
	if reached.Title == "" {
		return amounts
	}
	return withProject(reached.Project, reached.Title) + " · " + amounts
}
