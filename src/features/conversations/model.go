// Package conversations reads the transcript an agent records of its session
// and turns it into the messages of a chat, for the experimental chat view.
// The agent keeps running in its terminal: what the user writes in the chat
// is typed into that terminal.
package conversations

// Roles of a message.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	// RoleNotice is a line of the application rather than of a person, such
	// as an interrupted turn or a command.
	RoleNotice = "notice"
	// RoleQueued is a message the user sent while the agent worked, which
	// waits for the agent to take it.
	RoleQueued = "queued"
	// CompactedNotice is the notice of a compaction of the conversation.
	CompactedNotice = "Conversation compacted"
)

// Kinds of the parts of a message.
const (
	PartText     = "text"
	PartThinking = "thinking"
	PartTool     = "tool"
	// PartImage is an image the user sent; Image refers to it, for Image to read.
	PartImage = "image"
)

// Conversation is the chat of the agent running in a terminal.
type Conversation struct {
	// Supported is false for agents whose transcript the chat cannot read.
	Supported bool `json:"supported"`
	// Revision changes whenever the transcript does; the frontend passes it
	// back to learn that nothing changed without receiving the messages.
	Revision string    `json:"revision"`
	Changed  bool      `json:"changed"`
	Messages []Message `json:"messages"`
	// Truncated tells that older messages were left out.
	Truncated bool `json:"truncated"`
	// AsksForTrust tells that the agent asks in its terminal whether to trust
	// its folder, before anything else.
	AsksForTrust bool `json:"asksForTrust"`
	// AsksInTerminal is the menu the agent waits on in its terminal, such as
	// a plan to approve or a model switch, when the chat can answer it.
	AsksInTerminal *TerminalMenu `json:"asksInTerminal"`
}

// Message is a turn of the user or of the agent.
type Message struct {
	ID    string `json:"id"`
	Role  string `json:"role"`
	Time  string `json:"time"`
	Parts []Part `json:"parts"`
}

// Part is a piece of a message: text, reasoning or a tool call.
type Part struct {
	Kind string    `json:"kind"`
	Text string    `json:"text"`
	Tool *ToolCall `json:"tool,omitempty"`
	// Image refers to the image of an image part within the transcript, so
	// the conversation does not carry the image itself.
	Image string `json:"image,omitempty"`
	// Model is the model a /model command switched the agent to, on the
	// notice that tells it, by the name the agent shows.
	Model string `json:"model,omitempty"`
	// ModelID is that model as the agent takes it on its command line.
	ModelID string `json:"modelId,omitempty"`
}

// ToolCall is a tool the agent used and what it returned.
type ToolCall struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Summary is the gist of the call, such as the command or the file.
	Summary string `json:"summary"`
	Input   string `json:"input"`
	// Diff is the change of a file edit, in unified form, when there is one.
	Diff   string `json:"diff"`
	Output string `json:"output"`
	Done   bool   `json:"done"`
	Failed bool   `json:"failed"`
	// Subagent is set when the call starts a subagent of the agent.
	Subagent *Subagent `json:"subagent,omitempty"`
}

// Subagent is a helper agent the agent started for part of its work; its
// result is the output of the call that started it.
type Subagent struct {
	// Type is the kind of subagent, such as "Explore" or "general-purpose".
	Type        string `json:"type"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	// Model is the model the subagent was asked to use, empty for the default.
	Model string `json:"model"`
}
