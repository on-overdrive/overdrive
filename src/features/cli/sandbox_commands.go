package cli

import (
	"regexp"
	"strings"
)

// toolSandboxRun runs a command outside the sandbox of the agent.
const toolSandboxRun = "sandbox_run"

// SandboxTools names the tools only an agent in a sandbox needs, to leave
// them out for the others.
func SandboxTools() []string {
	return []string{toolSandboxRun}
}

func (operation *commands) runOutsideSandbox(current *call) (any, error) {
	command := shellScript(current.takeCommandWords())
	reason := current.flags.String("reason", "", "")
	timeout := current.flags.Duration("timeout", 0, "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	if strings.TrimSpace(command) == "" {
		return nil, usage("sandbox run: give the command after --")
	}
	if err := requireProof(current); err != nil {
		return nil, err
	}
	return operation.ports.Sandbox.Run(current.operationContext, SandboxExit{
		TaskID: current.invocation.TaskID, TerminalID: current.invocation.AgentID,
		Command: command, Directory: current.invocation.WorkingDirectory, Reason: *reason, Timeout: *timeout,
	})
}

// plainWord matches what a shell reads as one word without quotes.
var plainWord = regexp.MustCompile(`^[\w@%+=:,./-]+$`)

// shellScript is the script of a command: a single word is one already, and
// several keep the quotes the calling shell removed.
func shellScript(words []string) string {
	if len(words) == 1 {
		return words[0]
	}
	quoted := make([]string, len(words))
	for index, word := range words {
		quoted[index] = word
		if !plainWord.MatchString(word) {
			quoted[index] = "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
		}
	}
	return strings.Join(quoted, " ")
}
