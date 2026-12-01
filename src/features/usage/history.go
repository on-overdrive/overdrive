package usage

import (
	"encoding/json"
	"time"
)

const (
	historySettingKey = "usage.history"
	// historyRetention keeps a month, to replay the projection over several
	// seven day windows; the projection learns from less, see learningSpan.
	historyRetention = 30 * 24 * time.Hour
	// sampleInterval spaces the samples kept of a steady usage.
	sampleInterval = time.Minute
)

// SettingsStore keeps the usage history between launches.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// Sample is the share of the plan limits used at a moment, and when each
// limit resets; older samples lack the reset times.
type Sample struct {
	At               time.Time `json:"at"`
	FiveHour         float64   `json:"fiveHour"`
	SevenDay         float64   `json:"sevenDay"`
	FiveHourResetsAt time.Time `json:"fiveHourResetsAt,omitzero"`
	SevenDayResetsAt time.Time `json:"sevenDayResetsAt,omitzero"`
}

func loadHistory(settings SettingsStore) []Sample {
	if settings == nil {
		return nil
	}
	value, found, err := settings.Get(historySettingKey)
	if err != nil || !found {
		return nil
	}
	var samples []Sample
	_ = json.Unmarshal([]byte(value), &samples)
	return samples
}

// appendSample adds a sample unless the last one is recent and the same, and
// forgets the samples older than the retention.
func appendSample(samples []Sample, sample Sample) ([]Sample, bool) {
	if count := len(samples); count > 0 {
		last := samples[count-1]
		if sample.At.Sub(last.At) < sampleInterval && last.FiveHour == sample.FiveHour && last.SevenDay == sample.SevenDay {
			return samples, false
		}
	}
	samples = append(samples, sample)
	threshold := sample.At.Add(-historyRetention)
	first := 0
	for first < len(samples) && samples[first].At.Before(threshold) {
		first++
	}
	return samples[first:], true
}
