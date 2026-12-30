// Package bots keeps the bots of the user: agents with a name, a face, a
// personality written in soul.md and a memory of their own, each living in a
// folder of the application. A bot runs as an agent in its folder; every
// conversation with it is another agent terminal there, and it drives
// Overdrive through its command line. It reaches other features only through
// the interfaces declared in ports.go, implemented in src/app.
package bots

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	maximumNameLength   = 40
	maximumAvatarLength = 24
)

// Avatar is the face of a bot, made of parts the interface draws. Empty
// parts take their default.
type Avatar struct {
	Shape string `json:"shape" yaml:"shape"`
	Eyes  string `json:"eyes" yaml:"eyes"`
	Mouth string `json:"mouth" yaml:"mouth"`
	// Accessory is worn on the head, Eyewear on the eyes, and Held is in hand.
	Accessory string `json:"accessory" yaml:"accessory"`
	Eyewear   string `json:"eyewear" yaml:"eyewear,omitempty"`
	Held      string `json:"held" yaml:"held,omitempty"`
	Color     string `json:"color" yaml:"color"`
	// Motion is how the bot moves while it works.
	Motion string `json:"motion" yaml:"motion,omitempty"`
	// Temperament is the character the whole face shows, and soul.md tells.
	Temperament string `json:"temperament" yaml:"temperament,omitempty"`
}

// ServerSelection is an MCP server of the library a bot gets, with the tools
// it leaves out.
type ServerSelection struct {
	// ServerID is the identifier of the server in the library of
	// mcpservers; a server since removed or turned off is not given.
	ServerID string `json:"serverId" yaml:"serverId"`
	// LeftOutTools are the tools of the server the bot does not get, by name.
	// An agent that cannot leave a tool out gets the whole server.
	LeftOutTools []string `json:"leftOutTools" yaml:"leftOutTools,omitempty"`
}

// AgentSettings are how the agent of a bot starts, besides which agent it is.
// A bot saved before they existed has none set, and starts as it always did.
type AgentSettings struct {
	// Choice is the model and effort of the bot; empty keeps the model the
	// options of its agent give the work of bots.
	Choice domain.ModelChoice `json:"choice" yaml:"choice,omitempty"`
	// ProfileIdentifier is the context profile given to the agent; empty for none.
	ProfileIdentifier string `json:"profileIdentifier" yaml:"profile,omitempty"`
	// Servers are the MCP servers of the library the bot gets.
	Servers []ServerSelection `json:"servers" yaml:"servers,omitempty"`
	// LeftOutOverdriveTools are the tools of the MCP server of Overdrive the
	// bot does not get, on top of those turned off in Token savings.
	LeftOutOverdriveTools []string `json:"leftOutOverdriveTools" yaml:"leftOutOverdriveTools,omitempty"`
}

// Bot is a bot as the interface shows it.
type Bot struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	ProviderIdentifier string `json:"providerIdentifier"`
	Avatar             Avatar `json:"avatar"`
	// HasImage tells that the bot has an image of its own, drawn in place of
	// its face, which stays saved underneath. Image returns it.
	HasImage bool `json:"hasImage"`
	// Pinned bots show first. Order is the place of the bot among the bots
	// of the same kind, the list being sorted already: pinned bots first, each
	// kind by order.
	Pinned bool `json:"pinned"`
	Order  int  `json:"order"`
	AgentSettings
	// Folder holds soul.md, the memory and the instructions of the bot.
	Folder string `json:"folder"`
	// ProjectID and TaskID are the hidden project of the folder and its
	// workspace, where the conversations run.
	ProjectID string    `json:"projectId"`
	TaskID    string    `json:"taskId"`
	CreatedAt time.Time `json:"createdAt"`
}

// Draft is what the user chooses to create or change a bot. Its soul is not
// part of it: the user writes soul.md in an editor.
type Draft struct {
	Name               string `json:"name"`
	ProviderIdentifier string `json:"providerIdentifier"`
	Avatar             Avatar `json:"avatar"`
	AgentSettings
}

// Conversation is a session of the agent of a bot.
type Conversation struct {
	// Title names the conversation, from how it started; empty until known.
	Title      string `json:"title"`
	SessionID  string `json:"sessionId"`
	TerminalID string `json:"terminalId"`
	// StartedAt is when its first message was written, else when its agent
	// last started.
	StartedAt time.Time  `json:"startedAt"`
	EndedAt   *time.Time `json:"endedAt"`
	// Running tells that the agent of the conversation runs.
	Running bool `json:"running"`
	// LastActivityAt is when the last message of the conversation was written,
	// else when it ended, else when it started.
	LastActivityAt time.Time `json:"lastActivityAt"`
	// Pinned conversations show first, in the order they were pinned.
	Pinned bool `json:"pinned"`
	// FolderID is the folder the conversation sits in; empty outside any.
	FolderID string `json:"folderId"`
}

func (draft Draft) normalized() (Draft, error) {
	draft.Name = strings.TrimSpace(draft.Name)
	draft.ProviderIdentifier = strings.TrimSpace(draft.ProviderIdentifier)
	switch {
	case draft.Name == "":
		return Draft{}, failures.New(failures.KindInvalidInput, "give the bot a name")
	case utf8.RuneCountInString(draft.Name) > maximumNameLength:
		return Draft{}, failures.New(failures.KindInvalidInput, "the name of a bot holds at most 40 characters")
	case draft.ProviderIdentifier == "":
		return Draft{}, failures.New(failures.KindInvalidInput, "choose the agent the bot runs on")
	}
	for _, part := range []*string{&draft.Avatar.Shape, &draft.Avatar.Eyes, &draft.Avatar.Mouth, &draft.Avatar.Accessory, &draft.Avatar.Eyewear, &draft.Avatar.Held, &draft.Avatar.Color, &draft.Avatar.Motion, &draft.Avatar.Temperament} {
		*part = strings.TrimSpace(*part)
		if len(*part) > maximumAvatarLength {
			return Draft{}, failures.New(failures.KindInvalidInput, "unknown part of a face")
		}
	}
	draft.AgentSettings = draft.AgentSettings.normalized()
	return draft, nil
}

// normalized trims the settings and drops what repeats; lists are never nil,
// so the interface reads arrays.
func (settings AgentSettings) normalized() AgentSettings {
	settings.Choice = domain.ModelChoice{Model: strings.TrimSpace(settings.Choice.Model), Effort: strings.TrimSpace(settings.Choice.Effort)}
	settings.ProfileIdentifier = strings.TrimSpace(settings.ProfileIdentifier)
	settings.LeftOutOverdriveTools = uniqueNames(settings.LeftOutOverdriveTools)
	servers := []ServerSelection{}
	for _, selection := range settings.Servers {
		selection.ServerID = strings.TrimSpace(selection.ServerID)
		if selection.ServerID == "" || slices.ContainsFunc(servers, func(other ServerSelection) bool { return other.ServerID == selection.ServerID }) {
			continue
		}
		selection.LeftOutTools = uniqueNames(selection.LeftOutTools)
		servers = append(servers, selection)
	}
	settings.Servers = servers
	return settings
}

// uniqueNames trims names and keeps each one once, in order.
func uniqueNames(names []string) []string {
	unique := []string{}
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(unique, name) {
			unique = append(unique, name)
		}
	}
	return unique
}
