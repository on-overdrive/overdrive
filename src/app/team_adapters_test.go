package app

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/teams"
)

func TestLastRequestIsTheLastOneOfTheUser(t *testing.T) {
	said := func(role string, time string, text string) conversations.Message {
		return conversations.Message{Role: role, Time: time, Parts: []conversations.Part{{Kind: conversations.PartText, Text: text}}}
	}
	messages := []conversations.Message{
		said(conversations.RoleUser, "1", "Fix the login"),
		said(conversations.RoleUser, "2", "A message from me: keep the old route, not from the user table"),
		said(conversations.RoleAssistant, "3", "Done"),
		said(conversations.RoleUser, "4", "A message from Overdrive about the agents sharing your folder, not from the user:\n\nAnother agent…"),
		said(conversations.RoleUser, "5", "A message from the Codex agent sharing your folder, not from the user, sent through Overdrive:\n\nHi"),
	}
	if request := lastRequest(messages); request.Time != "2" {
		t.Fatalf("request = %+v, want the last one of the user", request)
	}
	if request := lastRequest(messages[2:]); request != (teams.SaidMessage{}) {
		t.Fatalf("request = %+v, want none", request)
	}
}
