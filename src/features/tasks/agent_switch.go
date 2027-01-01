package tasks

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// SwitchAgent restarts the agent of a task on an instruction with the model,
// effort and mode of the request. The same agent resumes its session; another
// one reads what the previous one did first, and resumes its own last session
// in the task when it has one. With StartFresh, the conversation is a new one, and
// with SessionID, that one.
func SwitchAgent(service *Service, request AgentStartRequest) error {
	return service.orchestrator.switchAgent(request)
}

func (orchestrator *Orchestrator) switchAgent(request AgentStartRequest) error {
	if !orchestrator.dependencies.Agents.SupportsPrompt(request.ProviderIdentifier) {
		return failures.New(failures.KindInvalidInput, "this agent cannot be given a first instruction")
	}
	if request.TerminalID == "" {
		request.TerminalID = domain.AgentTerminalID(request.TaskID)
	}
	previous, err := orchestrator.sessionToResume(request.TaskID, request.TerminalID, "")
	if err != nil && !failures.Is(err, failures.KindNotFound) {
		return err
	}
	// A new conversation takes nothing over: its instruction says it all.
	if err == nil && !request.StartFresh && previous.ProviderIdentifier != request.ProviderIdentifier {
		if request, err = orchestrator.takingOver(request, previous); err != nil {
			return err
		}
	}
	request.Configured = true
	return orchestrator.RestartAgent(request)
}

// takingOver completes the start of an agent that takes over from the session
// of another one.
func (orchestrator *Orchestrator) takingOver(request AgentStartRequest, previous domain.AgentSession) (AgentStartRequest, error) {
	task, err := orchestrator.dependencies.Repository.Find(request.TaskID)
	if err != nil {
		return request, err
	}
	path, err := orchestrator.dependencies.Contexts.WriteHandoff(task.WorktreePath, HandoffRendering{
		TaskTitle:     task.Title,
		PreviousAgent: previous.ProviderIdentifier,
		Transcript:    orchestrator.dependencies.Agents.Transcript(previous.ProviderIdentifier, previous.ProviderSessionIdentifier),
		Notes:         request.Prompt,
	})
	if err != nil {
		return request, err
	}
	sessions, err := orchestrator.dependencies.Sessions.List(request.TaskID)
	if err != nil {
		return request, err
	}
	for _, session := range sessions {
		if request.SessionID == "" && session.ProviderIdentifier == request.ProviderIdentifier && session.TerminalID == request.TerminalID && session.Resumable() {
			request.SessionID = session.ID
			break
		}
	}
	request.Prompt = "Take over this task from another agent: read " + path + " first.\n\n" + request.Prompt
	return request, nil
}
