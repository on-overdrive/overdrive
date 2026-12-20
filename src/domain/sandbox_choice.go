package domain

// SandboxChoice tells whether one agent runs in a sandbox: as the options of
// its agent say, or on or off for it alone.
type SandboxChoice string

const (
	// SandboxChoiceDefault follows the options of the agent.
	SandboxChoiceDefault SandboxChoice = ""
	// SandboxChoiceOn confines the agent, when it can be and the options of
	// its agent allow it.
	SandboxChoiceOn SandboxChoice = "on"
	// SandboxChoiceOff leaves the agent free.
	SandboxChoiceOff SandboxChoice = "off"
)

// SandboxChoiceOf is the choice that keeps an agent as it runs.
func SandboxChoiceOf(sandboxed bool) SandboxChoice {
	if sandboxed {
		return SandboxChoiceOn
	}
	return SandboxChoiceOff
}
