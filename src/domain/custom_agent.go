package domain

import "strings"

// CustomAgentDefinition declares a command line agent without built-in
// support, such as aider or gemini, by the user or a plugin.
type CustomAgentDefinition struct {
	Identifier  string   `json:"identifier"`
	DisplayName string   `json:"displayName"`
	Command     []string `json:"command"`
	// ResumeCommand continues a session and may contain {session}.
	ResumeCommand []string `json:"resumeCommand"`
	// ResumeLastCommand continues the most recent session of the directory.
	ResumeLastCommand []string `json:"resumeLastCommand"`
	Source            string   `json:"source"`
}

// Validate reports whether the definition can launch an agent.
func (definition CustomAgentDefinition) Validate() error {
	if strings.TrimSpace(definition.Identifier) == "" || strings.TrimSpace(definition.DisplayName) == "" {
		return errEmptyField("custom agent identifier and name")
	}
	if len(definition.Command) == 0 || strings.TrimSpace(definition.Command[0]) == "" {
		return errEmptyField("custom agent command")
	}
	return nil
}
