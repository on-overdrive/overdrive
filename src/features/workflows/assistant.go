package workflows

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

const assistantTimeout = 5 * time.Minute

// AgentOption is an agent a stage can choose, with its settings.
type AgentOption struct {
	Identifier string
	Models     []string
	Efforts    []string
	Modes      []ModeOption
}

// ModeOption is a permission mode of an agent.
type ModeOption struct {
	Identifier string
	// Dangerous marks a mode that lets the agent act without asking.
	Dangerous bool
}

// Assistants are the agents that can change a workflow, and those its stages
// can choose.
type Assistants interface {
	// Command fails for an agent that cannot answer a single question. An
	// empty model or effort is the one the agent is set to.
	Command(providerIdentifier string, model string, effort string) (oneshot.Command, error)
	Options() []AgentOption
}

// Exchange is a request of the user and what the agent answered.
type Exchange struct {
	Question    string `json:"question"`
	Explanation string `json:"explanation"`
}

// ImprovementRequest is what the user wants of a workflow.
type ImprovementRequest struct {
	Workflow Workflow `json:"workflow"`
	Question string   `json:"question"`
	// Exchanges are those before, the oldest first, to follow up on.
	Exchanges          []Exchange `json:"exchanges"`
	ProviderIdentifier string     `json:"providerIdentifier"`
	// Model and Effort are for this request alone; empty for those of the agent.
	Model  string `json:"model"`
	Effort string `json:"effort"`
}

// Improvement is the answer of the agent.
type Improvement struct {
	Explanation string `json:"explanation"`
	// Workflow is the workflow changed, not saved; nil when the agent only
	// replied.
	Workflow *Workflow `json:"workflow"`
}

// AssistantService lets the user change a workflow by asking an agent. The
// agent only proposes: nothing is saved here.
type AssistantService struct {
	repository *Repository
	assistants Assistants
}

// NewAssistantService returns the assistant of the workflows.
func NewAssistantService(repository *Repository, assistants Assistants) *AssistantService {
	return &AssistantService{repository: repository, assistants: assistants}
}

// Improve asks an agent to change a workflow, or to answer about it.
// Cancelling the call stops the agent.
func (service *AssistantService) Improve(ctx context.Context, request ImprovementRequest) (Improvement, error) {
	if strings.TrimSpace(request.Question) == "" {
		return Improvement{}, invalid("say what to change in the workflow")
	}
	command, err := service.assistants.Command(request.ProviderIdentifier, request.Model, request.Effort)
	if err != nil {
		return Improvement{}, err
	}
	occupied, err := service.occupiedStages(request.Workflow)
	if err != nil {
		return Improvement{}, err
	}
	options := service.assistants.Options()
	prompt, err := improvementPrompt(request, options, occupied)
	if err != nil {
		return Improvement{}, err
	}
	// An empty folder, so that the agent reads nothing else of the user's.
	directory, err := os.MkdirTemp("", "overdrive-workflow-")
	if err != nil {
		return Improvement{}, fmt.Errorf("creating the folder of the assistant: %w", err)
	}
	defer func() { _ = os.RemoveAll(directory) }()
	reply, err := oneshot.Run(ctx, command, directory, prompt, assistantTimeout)
	if err != nil {
		return Improvement{}, err
	}
	return readImprovement(reply, request.Workflow, options)
}

// occupiedStages names the stages where the user or an agent put a task.
func (service *AssistantService) occupiedStages(workflow Workflow) ([]string, error) {
	placements, err := service.repository.Placements()
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, stage := range workflow.Stages {
		if slices.ContainsFunc(placements, func(placement Placement) bool {
			return placement.WorkflowID == workflow.ID && placement.StageID == stage.ID
		}) {
			names = append(names, stage.Name)
		}
	}
	return names, nil
}

// readImprovement separates the workflow an agent wrote from its explanation.
func readImprovement(reply string, before Workflow, options []AgentOption) (Improvement, error) {
	explanation, content := separated(reply)
	if content == "" {
		return Improvement{Explanation: explanation}, nil
	}
	changed, err := decodeBlueprint([]byte(content))
	if err != nil {
		return Improvement{}, failures.Wrap(failures.KindInvalidInput, "the agent wrote a workflow that does not work: "+failures.Text(err)+". Ask again", err)
	}
	changed.ID, changed.CreatedAt = before.ID, before.CreatedAt
	changed.Input = improvedInput(changed.Input, before.Input)
	for index := range changed.Stages {
		stage := &changed.Stages[index]
		former, found := before.stage(stage.ID)
		if found {
			stage.X, stage.Y = former.X, former.Y
		}
		if (!found || stage.Agent != former.Agent) && !stage.Agent.among(options) {
			return Improvement{}, invalid("the agent chose an agent or a setting that does not exist for “" + stage.Name + "”: ask again")
		}
	}
	return Improvement{Explanation: explanation, Workflow: &changed}, nil
}

// improvedInput keeps the place of the input, which the agent does not see.
func improvedInput(changed *Input, before *Input) *Input {
	if changed == nil || before == nil {
		return before
	}
	return &Input{Source: changed.Source, X: before.X, Y: before.Y}
}

// among reports whether an agent and its settings can be chosen. Any model
// can: the lists of models are only suggestions.
func (choice AgentChoice) among(options []AgentOption) bool {
	if choice.ProviderIdentifier == "" {
		return choice == AgentChoice{}
	}
	index := slices.IndexFunc(options, func(option AgentOption) bool { return option.Identifier == choice.ProviderIdentifier })
	if index < 0 {
		return false
	}
	knownMode := slices.ContainsFunc(options[index].Modes, func(mode ModeOption) bool { return mode.Identifier == choice.Mode })
	return (choice.Effort == "" || slices.Contains(options[index].Efforts, choice.Effort)) && (choice.Mode == "" || knownMode)
}
