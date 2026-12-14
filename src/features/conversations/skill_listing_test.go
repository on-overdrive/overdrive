package conversations

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	wholeListing = `{"type":"attachment","isSidechain":false,"attachment":{"type":"skill_listing","isInitial":true,` +
		`"names":["dataviz","claude-api","ship-local","frontend-design:frontend-design"],` +
		`"content":"- dataviz: Draw charts\n- claude-api: Reference of the API\nTRIGGER: read it first\n- ship-local (ship): Push the work\n- frontend-design:frontend-design: Design pages"}}`
	addedListing = `{"type":"attachment","isSidechain":false,"attachment":{"type":"skill_listing","isInitial":false,` +
		`"names":["deploy"],"content":"- deploy: Deploy the application"}}`
	laterListing = `{"type":"attachment","isSidechain":false,"attachment":{"type":"skill_listing","isInitial":true,` +
		`"names":["dataviz"],"content":"- dataviz: Draw charts"}}`
	subagentListing = `{"type":"attachment","isSidechain":true,"attachment":{"type":"skill_listing","isInitial":true,` +
		`"names":["hidden"],"content":"- hidden: Of a subagent"}}`
	quotedListing = `{"type":"user","message":{"role":"user","content":"what is a skill_listing?"}}`
)

func TestReadClaudeSkills(t *testing.T) {
	whole := []Command{
		{Name: "dataviz", Description: "Draw charts", Source: "skill"},
		{Name: "claude-api", Description: "Reference of the API", Source: "skill"},
		{Name: "ship", Description: "Push the work", Source: "skill"},
		{Name: "frontend-design:frontend-design", Description: "Design pages", Source: "skill"},
	}
	deploy := Command{Name: "deploy", Description: "Deploy the application", Source: "skill"}
	for _, test := range []struct {
		name  string
		lines []string
		want  []Command
	}{
		{"no listing", []string{quotedListing}, []Command{}},
		{"a whole listing", []string{wholeListing, quotedListing}, whole},
		{"skills added later", []string{wholeListing, addedListing}, append(append([]Command{}, whole...), deploy)},
		{"a whole listing replaces the previous", []string{wholeListing, addedListing, laterListing}, whole[:1]},
		{"subagents are left out", []string{laterListing, subagentListing}, whole[:1]},
		{"a name without its entry", []string{strings.Replace(laterListing, "- dataviz: Draw charts", "", 1)}, []Command{{Name: "dataviz", Source: "skill"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			skills, err := readClaudeSkills(strings.NewReader(strings.Join(test.lines, "\n")))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(skills, test.want) {
				t.Fatalf("skills = %+v, want %+v", skills, test.want)
			}
		})
	}
}

func TestCommandsIncludeTheSkillsTheAgentLists(t *testing.T) {
	home, transcript := t.TempDir(), filepath.Join(t.TempDir(), "session.jsonl")
	write(t, filepath.Join(home, ".claude", "skills", "dataviz", "SKILL.md"),
		"---\nname: charts\ndescription: My charts\nargument-hint: [file]\n---\n")
	service := NewService(
		fakeSessions{"task:agent": {ID: "session", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "claude"}},
		fakeTranscripts{"claude": transcript}, &recordingTerminal{}, fakeWorktrees{}, nil)
	service.homeDirectory = home
	commandsByName := func() map[string]Command {
		t.Helper()
		commands, err := service.Commands("task", "task:agent", "claude-code")
		if err != nil {
			t.Fatal(err)
		}
		byName := map[string]Command{}
		for _, command := range commands {
			byName[command.Name] = command
		}
		return byName
	}

	write(t, transcript, wholeListing+"\n")
	commands := commandsByName()
	if commands["frontend-design:frontend-design"].Description != "Design pages" {
		t.Fatalf("missing the skill of a plugin: %+v", commands)
	}
	if got := commands["dataviz"]; got.Description != "My charts" || got.Argument != "[file]" {
		t.Fatalf("dataviz = %+v, want the one of its folder, with its argument", got)
	}
	if _, found := commands["charts"]; found {
		t.Fatal("a skill goes by the name of its folder")
	}

	file, err := os.OpenFile(transcript, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(addedListing + "\n"); err != nil {
		t.Fatal(err)
	}
	file.Close()
	if _, found := commandsByName()["deploy"]; !found {
		t.Fatal("missing the skill added since the first reading")
	}
}

func TestCommandsWithoutASession(t *testing.T) {
	service := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	service.homeDirectory = t.TempDir()
	commands, err := service.Commands("task", "task:agent", "claude-code")
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != len(builtinCommands["claude-code"]) {
		t.Fatalf("commands = %+v, want the built-in ones", commands)
	}
}
