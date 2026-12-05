// Package stayawake keeps the computer awake while agents work, the screen
// off and the session locked if the user wishes, and puts it to sleep once
// every agent is done.
package stayawake

// Options say how the computer behaves while it stays awake.
type Options struct {
	// SleepWhenDone puts the computer to sleep once no agent works any more.
	SleepWhenDone bool `json:"sleepWhenDone"`
	// LowPower turns the screen off and locks the session as soon as the
	// computer stays awake, and calms the interface.
	LowPower bool `json:"lowPower"`
}

// State is whether the computer stays awake, and for how long.
type State struct {
	Active bool `json:"active"`
	// Supported is false where the system offers no way to stay awake.
	Supported bool    `json:"supported"`
	Options   Options `json:"options"`
	// WorkingAgents counts the agents at work at the latest check.
	WorkingAgents int `json:"workingAgents"`
	// SleepsAt is when the computer goes to sleep, in Unix milliseconds, now
	// that every agent is done; zero when no sleep is coming.
	SleepsAt int64 `json:"sleepsAt"`
}
