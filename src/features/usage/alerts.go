package usage

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	alertSettingKey = "usage.alerts"
	// alertCheckInterval is how often the pace of the limits is read again
	// without news of Claude Code.
	alertCheckInterval = 5 * time.Minute
	// alertQuietSpan is the least time between two readings when Claude Code
	// reports its usage often.
	alertQuietSpan = time.Minute
	// leastAlertThreshold is the lowest share a warning can be set at.
	leastAlertThreshold = 50
	// leastAlertPace keeps a pace too slow to matter from warning: a few
	// percents of the limit per hour at least.
	leastAlertPace = 2
)

// Levels of a usage alert.
const (
	AlertLevelLimit     = "limit"
	AlertLevelThreshold = "threshold"
)

// AlertSettings tell which plan limits warn when they fill up fast, and
// from which projected share.
type AlertSettings struct {
	FiveHour bool `json:"fiveHour"`
	SevenDay bool `json:"sevenDay"`
	// Threshold is the projected share, at the reset, that warns: 100 warns
	// only when the limit itself would be reached.
	Threshold float64 `json:"threshold"`
}

var defaultAlertSettings = AlertSettings{FiveHour: true, SevenDay: true, Threshold: 100}

// alertWatch remembers the alerts given, so that each warns once a window.
type alertWatch struct {
	mutex sync.Mutex
	// announced holds, for each window and level, the reset of the window
	// it was announced for.
	announced map[string]time.Time
	lastCheck time.Time
	woken     chan struct{}
}

// AlertSettings returns which limits warn, and from which share.
func (service *Service) AlertSettings() AlertSettings {
	settings := defaultAlertSettings
	if service.tracker.settings == nil {
		return settings
	}
	if value, found, err := service.tracker.settings.Get(alertSettingKey); err == nil && found {
		_ = json.Unmarshal([]byte(value), &settings)
	}
	return settings
}

// SetAlertSettings stores which limits warn, and from which share.
func (service *Service) SetAlertSettings(settings AlertSettings) error {
	if settings.Threshold < leastAlertThreshold || settings.Threshold > 100 {
		return failures.New(failures.KindInvalidInput, "warn from 50% to 100% of a limit")
	}
	if service.tracker.settings == nil {
		return nil
	}
	encoded, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	if err := service.tracker.settings.Set(alertSettingKey, string(encoded)); err != nil {
		return err
	}
	NudgeAlerts(service)
	return nil
}

// NudgeAlerts asks for the limits to be read again soon, as Claude Code
// reported new usage.
func NudgeAlerts(service *Service) {
	select {
	case service.alerts.woken <- struct{}{}:
	default:
	}
}

// WatchAlerts warns when a plan limit fills up fast, until the context ends.
func WatchAlerts(ctx context.Context, service *Service) {
	ticker := time.NewTicker(alertCheckInterval)
	defer ticker.Stop()
	for {
		service.checkAlerts()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-service.alerts.woken:
		}
	}
}

// checkAlerts reads the pace of each limit that warns, and announces the
// ones at risk, once a window and level.
func (service *Service) checkAlerts() {
	now := service.tracker.now()
	service.alerts.mutex.Lock()
	if now.Sub(service.alerts.lastCheck) < alertQuietSpan {
		service.alerts.mutex.Unlock()
		return
	}
	service.alerts.lastCheck = now
	service.alerts.mutex.Unlock()
	settings := service.AlertSettings()
	for window, watched := range map[string]bool{WindowFiveHour: settings.FiveHour, WindowSevenDay: settings.SevenDay} {
		if !watched {
			continue
		}
		report, err := service.Report(window)
		if err != nil {
			continue
		}
		level := alertLevel(report, settings.Threshold)
		if level == "" || !service.firstAlert(window, level, report.ResetsAt) {
			continue
		}
		service.tracker.publisher.Publish(domain.EventUsageAlert, alertOf(report, level))
	}
}

// alertLevel tells whether a window is at risk: the limit reached before the
// reset, else the threshold; empty when neither, or when the pace is slow.
func alertLevel(report WindowReport, threshold float64) string {
	projection := report.Projection
	if projection == nil || projection.RatePerHour < leastAlertPace {
		return ""
	}
	if projection.LimitAt != nil {
		return AlertLevelLimit
	}
	if threshold < 100 && projection.PercentageAtReset >= threshold {
		return AlertLevelThreshold
	}
	return ""
}

// firstAlert notes an alert and reports whether it is the first of its
// window and level; the limit warns even after the threshold did.
func (service *Service) firstAlert(window string, level string, resetsAt time.Time) bool {
	service.alerts.mutex.Lock()
	defer service.alerts.mutex.Unlock()
	key := window + "/" + level
	if service.alerts.announced[key].Equal(resetsAt) {
		return false
	}
	service.alerts.announced[key] = resetsAt
	return true
}

func alertOf(report WindowReport, level string) domain.UsageAlertEvent {
	alert := domain.UsageAlertEvent{
		Window:         report.Window,
		Level:          level,
		UsedPercentage: report.UsedPercentage,
		ResetsAt:       report.ResetsAt,
		Consumers:      []domain.UsageConsumer{},
	}
	if report.Projection != nil {
		alert.ProjectedPercentage = report.Projection.PercentageAtReset
		alert.LimitAt = report.Projection.LimitAt
	}
	for _, consumer := range report.Consumers {
		alert.Consumers = append(alert.Consumers, domain.UsageConsumer{
			TaskID:     consumer.TaskID,
			TerminalID: consumer.TerminalID,
			Title:      consumer.Title,
			Project:    consumer.Project,
			Share:      consumer.Share,
		})
	}
	return alert
}
