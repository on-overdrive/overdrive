package conversations

import (
	"strings"
	"unicode"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// GuidedAgent is the state of an agent another one writes to, as the rest of
// the application knows it.
type GuidedAgent struct {
	TaskID     string
	TerminalID string
	Running    bool
	// Working tells that the agent is in the middle of a turn.
	Working bool
	// Waiting tells that the agent waits for the user, be it after a turn that
	// ended with a question.
	Waiting bool
	// Asking tells that a permission or a question is open in its terminal.
	Asking bool
	// ReportsRequests tells that the agent says when it asks for something.
	ReportsRequests bool
}

// Guide types the message of another agent into an agent. It refuses when a
// permission or a question may be open in the terminal, as the Enter that
// sends the message would grant it in place of the user. With now, an agent
// at work reads the message before its turn ends.
func Guide(service *Service, agent GuidedAgent, text string, now bool) error {
	if !agent.Running {
		return failures.New(failures.KindConflict, "this agent does not run: resume it with the message as its prompt")
	}
	if err := checkPromptIsFree(service, agent); err != nil {
		return err
	}
	text = typeable(text)
	if now && agent.Working {
		return service.SendNow(agent.TaskID, agent.TerminalID, text)
	}
	return service.Send(agent.TaskID, agent.TerminalID, text)
}

// TellForUser types a message the user wrote away from the agent, as in the
// factory. It follows Guide, and also reaches an agent that waits for its
// first instruction, unless its terminal shows something to confirm.
func TellForUser(service *Service, agent GuidedAgent, text string) error {
	if agent.Running && !agent.Asking && !agent.Waiting {
		conversation, err := service.Conversation(agent.TaskID, agent.TerminalID, "")
		if err != nil {
			return err
		}
		if conversation.Supported && len(conversation.Messages) == 0 {
			if conversation.AsksForTrust || conversation.AsksInTerminal != nil || service.asksToConfirm(agent.TerminalID) {
				return failures.New(failures.KindConflict, "this agent asks something before it starts: answer it first")
			}
			return service.Send(agent.TaskID, agent.TerminalID, typeable(text))
		}
	}
	return Guide(service, agent, text, false)
}

// InterruptGuided stops the turn of an agent at work. At its prompt, or in
// front of a request, the same key would do something else.
func InterruptGuided(service *Service, agent GuidedAgent) error {
	if !agent.Running || !agent.Working || agent.Asking {
		return failures.New(failures.KindConflict, "this agent is not at work: there is no turn to interrupt")
	}
	return service.Interrupt(agent.TaskID, agent.TerminalID)
}

func checkPromptIsFree(service *Service, agent GuidedAgent) error {
	waitsForUser := failures.New(failures.KindConflict,
		"this agent asks for a permission or an answer only the user can give: tell them")
	if agent.Asking {
		return waitsForUser
	}
	conversation, err := service.Conversation(agent.TaskID, agent.TerminalID, "")
	if err != nil {
		return err
	}
	if !conversation.Supported {
		if !agent.ReportsRequests {
			return failures.New(failures.KindConflict,
				"Overdrive cannot tell whether this agent waits for a permission, so nothing is typed into it")
		}
		if agent.Waiting {
			return waitsForUser
		}
		return nil
	}
	if len(conversation.Messages) == 0 {
		// It may still ask whether to trust the folder.
		return failures.New(failures.KindConflict,
			"this agent has not started its conversation yet: stop it, then start it with a prompt")
	}
	if !hasToolUnderWay(conversation.Messages) {
		return nil
	}
	if agent.Waiting {
		return waitsForUser
	}
	if !agent.ReportsRequests {
		return failures.New(failures.KindConflict,
			"this agent is running a command, or asks to run it: wait for the end of its turn")
	}
	return nil
}

// hasToolUnderWay reports whether a tool the agent called since the last
// message of the user has not returned: it runs, or waits for a permission.
func hasToolUnderWay(messages []Message) bool {
	for position := len(messages) - 1; position >= 0 && messages[position].Role != RoleUser; position-- {
		for _, part := range messages[position].Parts {
			if part.Tool != nil && !part.Tool.Done {
				return true
			}
		}
	}
	return false
}

// typeable drops the control characters of a text, which could end the paste
// it is typed as and press keys in the terminal.
func typeable(text string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) && character != '\n' && character != '\t' {
			return -1
		}
		return character
	}, text)
}
