package notifications

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// usageAlertTitles name the alert of each window and level; the interface
// translates them.
var usageAlertTitles = map[string]string{
	"fiveHour/limit":     "The 5-hour limit will be reached",
	"fiveHour/threshold": "The 5-hour limit fills up fast",
	"sevenDay/limit":     "The weekly limit will be reached",
	"sevenDay/threshold": "The weekly limit fills up fast",
}

// announceUsageAlert warns that a plan limit fills up fast, naming the
// conversations responsible; in front, the window shows the alert itself.
func (notifier *Notifier) announceUsageAlert(alert domain.UsageAlertEvent) {
	if !notifier.kindEnabled(EntryKindUsage) {
		return
	}
	title, known := usageAlertTitles[alert.Window+"/"+alert.Level]
	if !known {
		return
	}
	// The bell opens the task of the conversation that spends the most.
	taskID := ""
	for _, consumer := range alert.Consumers {
		if consumer.TaskID != "" {
			taskID = consumer.TaskID
			break
		}
	}
	native, _, ok := notifier.prepare(taskID)
	if !ok {
		return
	}
	body := usageAlertBody(alert, time.Local)
	notifier.record(Entry{Kind: EntryKindUsage, Title: title, Body: body, TaskID: taskID})
	if native == nil || notifier.inFront() {
		return
	}
	data := map[string]interface{}{}
	if taskID != "" {
		data[notificationTaskData] = taskID
	}
	notifier.sendWithSound(native, momentUsage, notifications.NotificationOptions{
		ID:    "usage-" + alert.Window + "-" + alert.Level,
		Title: title,
		Body:  body,
		Data:  data,
	})
}

// usageAlertBody tells when the limit is reached, or the share expected at
// the reset, then the conversations responsible with their part, in figures
// that need no translation: "≈ 15:40 · shop / Refactor the login 62%".
func usageAlertBody(alert domain.UsageAlertEvent, location *time.Location) string {
	parts := []string{}
	if alert.LimitAt != nil {
		parts = append(parts, "≈ "+clock(*alert.LimitAt, alert.Window, location))
	} else {
		parts = append(parts, fmt.Sprintf("→ %d%%", int(math.Round(alert.ProjectedPercentage))))
	}
	for _, consumer := range alert.Consumers {
		parts = append(parts, fmt.Sprintf("%s %d%%", withProject(consumer.Project, consumer.Title), int(math.Round(consumer.Share*100))))
	}
	return strings.Join(parts, " · ")
}

// withProject names a task after its project too, as tasks of several
// projects share a title such as "main".
func withProject(project string, title string) string {
	if project == "" || project == title {
		return title
	}
	return project + " / " + title
}

// clock writes a moment as an hour, with the day for the weekly window.
func clock(moment time.Time, window string, location *time.Location) string {
	local := moment.In(location)
	if window == "sevenDay" {
		return local.Format("02/01 15:04")
	}
	return local.Format("15:04")
}
