package tasks

import (
	"encoding/json"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// tokenSavingsSettingKey keeps the token savings, as JSON.
const tokenSavingsSettingKey = "agents.tokenSavings"

const (
	// defaultLargeConversationTokens is the context from which a
	// conversation counts as large, until the user chooses.
	defaultLargeConversationTokens = 150_000
	// minimumLargeConversationTokens keeps the threshold meaningful.
	minimumLargeConversationTokens = 10_000
	// maximumPercentage bounds the shares given in percent.
	maximumPercentage = 100
	// fallbackCacheLifetime is how long a conversation stays cached after
	// its agent ended, for the agents whose records Overdrive cannot read.
	fallbackCacheLifetime = 5 * time.Minute
)

// ResumePolicy tells what resuming a conversation that would cost many
// tokens does.
type ResumePolicy string

// The resume policies, from the most lenient to the strictest.
const (
	// ResumePolicyAllow resumes as usual.
	ResumePolicyAllow ResumePolicy = "allow"
	// ResumePolicyWarn asks the user first; the interface does the asking.
	ResumePolicyWarn ResumePolicy = "warn"
	// ResumePolicyStartFresh starts a new session instead.
	ResumePolicyStartFresh ResumePolicy = "startFresh"
)

// strictness orders the policies; an unknown one counts as allow.
func (policy ResumePolicy) strictness() int {
	switch policy {
	case ResumePolicyWarn:
		return 1
	case ResumePolicyStartFresh:
		return 2
	default:
		return 0
	}
}

func (policy ResumePolicy) valid() bool {
	return policy == ResumePolicyAllow || policy == ResumePolicyWarn || policy == ResumePolicyStartFresh
}

// TokenSavings are the preferences that keep agents from spending tokens
// for nothing.
type TokenSavings struct {
	// ExpiredCache applies to a conversation whose prompt cache expired:
	// resuming it sends the whole conversation again at the full price.
	ExpiredCache ResumePolicy `json:"expiredCache"`
	// LargeConversation applies to a conversation whose context holds at
	// least LargeConversationTokens.
	LargeConversation       ResumePolicy `json:"largeConversation"`
	LargeConversationTokens int          `json:"largeConversationTokens"`
	// AutoCompactPercentage is the share of the context at which the agent
	// compacts its conversation; zero keeps the agent's default.
	AutoCompactPercentage int `json:"autoCompactPercentage"`
	// SummarizeNewSession gives a new session started instead of a resume a
	// digest of the conversation it replaces.
	SummarizeNewSession bool `json:"summarizeNewSession"`
	// LeaveOutOverdriveTools keeps the MCP tools of Overdrive out of the
	// agents, whose definitions every request carries; agents still reach the
	// SSH connections through the command line of Overdrive.
	LeaveOutOverdriveTools bool `json:"leaveOutOverdriveTools"`
	// LeftOutOverdriveTools are the MCP tools of Overdrive, by name, the user
	// turned off one by one.
	LeftOutOverdriveTools []string `json:"leftOutOverdriveTools"`
	// PauseAutomaticWorkAtPercentage holds back the work agents start without
	// the user, such as schedules and the babysitter, while a usage limit of
	// the account is used this much; zero never holds it back.
	PauseAutomaticWorkAtPercentage int `json:"pauseAutomaticWorkAtPercentage"`
}

func defaultTokenSavings() TokenSavings {
	return TokenSavings{
		ExpiredCache:            ResumePolicyAllow,
		LargeConversation:       ResumePolicyAllow,
		LargeConversationTokens: defaultLargeConversationTokens,
		SummarizeNewSession:     true,
	}
}

// ConversationState is what the records of a conversation tell about its
// cost: until when its prompt cache stays warm and how large its context is.
type ConversationState struct {
	CacheExpiresAt time.Time
	ContextTokens  int
	// ContextWindow is the size of the context of the model, for the agents
	// Overdrive compacts itself; zero when unknown or when the agent compacts
	// at the chosen share on its own.
	ContextWindow int
	// PlanShare is how much of the plan limits of Claude resuming it would
	// use; nil for other agents or while it cannot be told.
	PlanShare *domain.PlanShare
}

// ConversationInspector reads the conversations of the agents whose records
// Overdrive can read.
type ConversationInspector interface {
	Conversation(providerIdentifier string, sessionIdentifier string) (ConversationState, bool)
	// Digest returns the end of a conversation as Markdown, built without
	// asking any model; false when it cannot be read.
	Digest(providerIdentifier string, sessionIdentifier string) (string, bool)
}

// ResumeCost tells what resuming an agent would cost, and what the token
// savings make of it.
type ResumeCost struct {
	// Action is the strictest policy among the reasons below.
	Action ResumePolicy `json:"action"`
	// CacheExpired is set when the cache expired and its policy is not allow.
	CacheExpired   bool      `json:"cacheExpired"`
	CacheExpiredAt time.Time `json:"cacheExpiredAt"`
	// LargeConversation is set when the conversation is large and its policy
	// is not allow.
	LargeConversation  bool `json:"largeConversation"`
	ConversationTokens int  `json:"conversationTokens"`
	// PlanShare is how much of the plan limits of Claude resuming would use,
	// an estimate; nil when unknown.
	PlanShare *domain.PlanShare `json:"planShare"`
}

// TokenSavings returns the token savings the user chose.
func (orchestrator *Orchestrator) TokenSavings() TokenSavings {
	savings := defaultTokenSavings()
	value, found, err := orchestrator.dependencies.Settings.Get(tokenSavingsSettingKey)
	if err != nil || !found {
		return savings
	}
	if json.Unmarshal([]byte(value), &savings) != nil {
		return defaultTokenSavings()
	}
	return savings
}

// SetTokenSavings stores the token savings.
func (orchestrator *Orchestrator) SetTokenSavings(savings TokenSavings) error {
	if !savings.ExpiredCache.valid() || !savings.LargeConversation.valid() {
		return failures.New(failures.KindInvalidInput, "unknown resume policy")
	}
	if savings.LargeConversationTokens < minimumLargeConversationTokens {
		return failures.New(failures.KindInvalidInput, "the size of a large conversation is too small")
	}
	if savings.AutoCompactPercentage < 0 || savings.AutoCompactPercentage > maximumPercentage ||
		savings.PauseAutomaticWorkAtPercentage < 0 || savings.PauseAutomaticWorkAtPercentage > maximumPercentage {
		return failures.New(failures.KindInvalidInput, "a share is a percentage")
	}
	encoded, err := json.Marshal(savings)
	if err != nil {
		return err
	}
	return orchestrator.dependencies.Settings.Set(tokenSavingsSettingKey, string(encoded))
}

// ResumeCost tells what resuming the agent of the request would cost. An
// agent already running, or a session nothing is known of, resumes freely.
func (orchestrator *Orchestrator) ResumeCost(request AgentStartRequest) ResumeCost {
	free := ResumeCost{Action: ResumePolicyAllow}
	terminalID := request.TerminalID
	if terminalID == "" {
		terminalID = domain.AgentTerminalID(request.TaskID)
	}
	if orchestrator.dependencies.Terminals.IsRunning(terminalID) {
		return free
	}
	session, err := orchestrator.sessionToResume(request.TaskID, terminalID, request.SessionID)
	if err != nil {
		return free
	}
	// As StartAgent, which resumes only a session of the agent it runs.
	providerIdentifier := request.ProviderIdentifier
	if providerIdentifier == "" {
		task, err := orchestrator.dependencies.Repository.Find(request.TaskID)
		if err != nil {
			return free
		}
		providerIdentifier = task.ProviderIdentifier
	}
	if providerIdentifier != "" && session.ProviderIdentifier != providerIdentifier {
		return free
	}
	return orchestrator.resumeCostOf(session, time.Now())
}

// resumeCostOf weighs resuming a session against the token savings. For an
// agent whose records cannot be read, the cache is taken to last a few
// minutes after the agent ended, and the size of the conversation is unknown.
func (orchestrator *Orchestrator) resumeCostOf(session domain.AgentSession, now time.Time) ResumeCost {
	cost := ResumeCost{Action: ResumePolicyAllow}
	if session.ProviderSessionIdentifier == "" {
		return cost
	}
	state, found := orchestrator.conversationState(session)
	if !found && session.EndedAt != nil {
		state, found = ConversationState{CacheExpiresAt: session.EndedAt.Add(fallbackCacheLifetime)}, true
	}
	if !found {
		return cost
	}
	return weighResume(orchestrator.TokenSavings(), state, now)
}

func (orchestrator *Orchestrator) conversationState(session domain.AgentSession) (ConversationState, bool) {
	inspector := orchestrator.dependencies.Conversations
	if inspector == nil || session.ProviderSessionIdentifier == "" {
		return ConversationState{}, false
	}
	return inspector.Conversation(session.ProviderIdentifier, session.ProviderSessionIdentifier)
}

// freshPrompt writes the handoff of a new session started instead of resuming
// one, and returns the first instruction pointing the agent at it. It returns
// nothing when the user wants no summary or the agent takes no instruction.
func (orchestrator *Orchestrator) freshPrompt(task domain.Task, replaced domain.AgentSession) string {
	if !orchestrator.TokenSavings().SummarizeNewSession || !orchestrator.dependencies.Agents.SupportsPrompt(replaced.ProviderIdentifier) {
		return ""
	}
	digest := ""
	if inspector := orchestrator.dependencies.Conversations; inspector != nil {
		digest, _ = inspector.Digest(replaced.ProviderIdentifier, replaced.ProviderSessionIdentifier)
	}
	path, err := orchestrator.dependencies.Contexts.WriteHandoff(task.WorktreePath, HandoffRendering{
		TaskTitle:     task.Title,
		PreviousAgent: replaced.ProviderIdentifier,
		Transcript:    orchestrator.dependencies.Agents.Transcript(replaced.ProviderIdentifier, replaced.ProviderSessionIdentifier),
		Digest:        digest,
		Continuation:  true,
	})
	if err != nil {
		return ""
	}
	return "Continue this task from your previous session: read " + path + " first."
}

// weighResume applies the token savings to the state of a conversation.
func weighResume(savings TokenSavings, state ConversationState, now time.Time) ResumeCost {
	cost := ResumeCost{Action: ResumePolicyAllow, ConversationTokens: state.ContextTokens, PlanShare: state.PlanShare}
	strictest := func(policy ResumePolicy) {
		if policy.strictness() > cost.Action.strictness() {
			cost.Action = policy
		}
	}
	if savings.ExpiredCache != ResumePolicyAllow && !state.CacheExpiresAt.IsZero() && !state.CacheExpiresAt.After(now) {
		cost.CacheExpired, cost.CacheExpiredAt = true, state.CacheExpiresAt
		strictest(savings.ExpiredCache)
	}
	if savings.LargeConversation != ResumePolicyAllow && state.ContextTokens >= savings.LargeConversationTokens {
		cost.LargeConversation = true
		strictest(savings.LargeConversation)
	}
	return cost
}
