// Package bots keeps the bots of the user: agents with a name, a face, a
// personality written in soul.md and a memory of their own, each living in a
// folder of the application. A bot runs as an agent in its folder; every
// conversation with it is another agent terminal there, and it drives
// Overdrive through its command line. It reaches other features only through
// the interfaces declared in ports.go, implemented in src/app.
package bots

import (
	"strings"
	"time"
	"unicode/utf8"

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

// Bot is a bot as the interface shows it.
type Bot struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	ProviderIdentifier string `json:"providerIdentifier"`
	Avatar             Avatar `json:"avatar"`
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
}

// Conversation is a session of the agent of a bot.
type Conversation struct {
	// Title names the conversation, from how it started; empty until known.
	Title      string     `json:"title"`
	SessionID  string     `json:"sessionId"`
	TerminalID string     `json:"terminalId"`
	StartedAt  time.Time  `json:"startedAt"`
	EndedAt    *time.Time `json:"endedAt"`
	// Running tells that the agent of the conversation runs.
	Running bool `json:"running"`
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
	return draft, nil
}
