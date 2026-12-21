package domain

import "time"

// UsageWindow is the share of a plan limit used in a rolling window.
type UsageWindow struct {
	UsedPercentage float64   `json:"usedPercentage"`
	ResetsAt       time.Time `json:"resetsAt"`
}

// AgentUsage is what an agent reports about its consumption: the share of
// its context window in use, and the plan limits of the account.
type AgentUsage struct {
	TaskID  string `json:"taskId"`
	AgentID string `json:"agentId"`
	Model   string `json:"model"`
	// ModelID is the identifier of the model, as the agent takes it on its
	// command line.
	ModelID string `json:"modelId"`
	// Effort is the reasoning effort level; empty when the model has none.
	Effort                string   `json:"effort"`
	ContextUsedPercentage *float64 `json:"contextUsedPercentage"`
	ContextTokens         int      `json:"contextTokens"`
	ContextWindowSize     int      `json:"contextWindowSize"`
	// AutoCompactWindowSize is the window ContextUsedPercentage is measured
	// against, the agent compacting before it fills; zero while unknown.
	AutoCompactWindowSize int          `json:"autoCompactWindowSize"`
	CostUSD               float64      `json:"costUsd"`
	FiveHour              *UsageWindow `json:"fiveHour"`
	SevenDay              *UsageWindow `json:"sevenDay"`
	UpdatedAt             time.Time    `json:"updatedAt"`
}

// LimitShare is how much of a plan limit something would use, next to how
// much of it is used already.
type LimitShare struct {
	// Percentage is the share of the limit it would use, an estimate.
	Percentage float64 `json:"percentage"`
	// UsedPercentage is the share of the limit used now.
	UsedPercentage float64 `json:"usedPercentage"`
}

// PlanShare is how much of each plan limit of Claude something would use;
// a limit is nil while its pace cannot be told.
type PlanShare struct {
	FiveHour *LimitShare `json:"fiveHour"`
	SevenDay *LimitShare `json:"sevenDay"`
}
