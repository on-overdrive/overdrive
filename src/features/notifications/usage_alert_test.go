package notifications

import (
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestUsageAlertBody(t *testing.T) {
	limitAt := time.Date(2026, 12, 16, 15, 40, 0, 0, time.UTC)
	consumers := []domain.UsageConsumer{{Title: "Refactor the login", Share: 0.62}, {Title: "Fix the tests", Share: 0.251}}
	tests := []struct {
		alert domain.UsageAlertEvent
		want  string
	}{
		{domain.UsageAlertEvent{Window: "fiveHour", LimitAt: &limitAt, Consumers: consumers}, "≈ 15:40 · Refactor the login 62% · Fix the tests 25%"},
		{domain.UsageAlertEvent{Window: "sevenDay", LimitAt: &limitAt}, "≈ 16/12 15:40"},
		{domain.UsageAlertEvent{Window: "fiveHour", ProjectedPercentage: 86.4}, "→ 86%"},
	}
	for _, test := range tests {
		if got := usageAlertBody(test.alert, time.UTC); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
