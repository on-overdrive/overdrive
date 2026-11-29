// Package usage follows what Claude Code reports through its status line:
// the context window of each task and the five hour and seven day limits of
// the account.
package usage

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// statusLinePayload is the part of the JSON Claude Code gives its status
// line command that this application reads.
type statusLinePayload struct {
	Model struct {
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Effort struct {
		Level string `json:"level"`
	} `json:"effort"`
	Cost struct {
		TotalCostUSD float64 `json:"total_cost_usd"`
	} `json:"cost"`
	ContextWindow struct {
		TotalInputTokens  int      `json:"total_input_tokens"`
		ContextWindowSize int      `json:"context_window_size"`
		UsedPercentage    *float64 `json:"used_percentage"`
	} `json:"context_window"`
	RateLimits struct {
		FiveHour *rateLimitWindow `json:"five_hour"`
		SevenDay *rateLimitWindow `json:"seven_day"`
	} `json:"rate_limits"`
}

type rateLimitWindow struct {
	UsedPercentage float64 `json:"used_percentage"`
	ResetsAt       int64   `json:"resets_at"`
}

// ParseStatusLine reads the status line JSON of Claude Code.
func ParseStatusLine(taskID string, payload []byte, now time.Time) (domain.AgentUsage, error) {
	var parsed statusLinePayload
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return domain.AgentUsage{}, fmt.Errorf("reading the status line: %w", err)
	}
	usage := domain.AgentUsage{
		TaskID:                taskID,
		Model:                 parsed.Model.DisplayName,
		Effort:                parsed.Effort.Level,
		ContextUsedPercentage: parsed.ContextWindow.UsedPercentage,
		ContextTokens:         parsed.ContextWindow.TotalInputTokens,
		ContextWindowSize:     parsed.ContextWindow.ContextWindowSize,
		CostUSD:               parsed.Cost.TotalCostUSD,
		FiveHour:              windowOf(parsed.RateLimits.FiveHour),
		SevenDay:              windowOf(parsed.RateLimits.SevenDay),
		UpdatedAt:             now,
	}
	return usage, nil
}

func windowOf(window *rateLimitWindow) *domain.UsageWindow {
	if window == nil {
		return nil
	}
	return &domain.UsageWindow{UsedPercentage: window.UsedPercentage, ResetsAt: time.Unix(window.ResetsAt, 0)}
}

// FormatStatusLine is the line shown under Claude Code when the user has no
// status line of their own: "Opus · context 8% · 5h 24% · 7d 41%".
func FormatStatusLine(usage domain.AgentUsage) string {
	parts := []string{}
	if usage.Model != "" {
		parts = append(parts, usage.Model)
	}
	if usage.ContextUsedPercentage != nil {
		parts = append(parts, "context "+percent(*usage.ContextUsedPercentage))
	}
	if usage.FiveHour != nil {
		parts = append(parts, "5h "+percent(usage.FiveHour.UsedPercentage))
	}
	if usage.SevenDay != nil {
		parts = append(parts, "7d "+percent(usage.SevenDay.UsedPercentage))
	}
	return strings.Join(parts, " · ")
}

func percent(value float64) string {
	return fmt.Sprintf("%d%%", int(math.Round(value)))
}
