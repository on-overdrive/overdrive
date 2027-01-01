package projectchoice

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
)

type fakeAgents struct{ arguments []string }

func (agents fakeAgents) Command(string) (oneshot.Command, error) {
	return oneshot.Command{AgentName: "Fake", Arguments: agents.arguments}, nil
}

type fakeProjects []Project

func (projects fakeProjects) Describe([]string) ([]Project, error) { return projects, nil }

var web, api = Project{ID: "web", Name: "web"}, Project{ID: "api", Name: "api"}

func TestParseReply(t *testing.T) {
	cases := map[string]string{
		"2": "api", " 1\n": "web", "The login page.\n\n**1**": "web", "`2`.": "api",
		"0": "", "3": "", "-1": "", "": "", "project 1": "",
	}
	for reply, want := range cases {
		if chosen, found := parseReply(reply, []Project{web, api}); chosen.ID != want || found != (want != "") {
			t.Errorf("parseReply(%q) = %q, %v", reply, chosen.ID, found)
		}
	}
}

func TestChooseAsksTheAgentOnlyWhenThereIsAChoice(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs echo")
	}
	request := Request{Work: "Fix the login"}
	answering := func(reply string) fakeAgents { return fakeAgents{arguments: []string{"echo", reply}} }
	chosen, err := NewService(answering("2"), fakeProjects{web, api}).Choose(context.Background(), request)
	if err != nil || chosen != "api" {
		t.Fatalf("chosen = %q, %v", chosen, err)
	}
	if chosen, err = NewService(nil, fakeProjects{web}).Choose(context.Background(), request); err != nil || chosen != "web" {
		t.Fatalf("the only project = %q, %v", chosen, err)
	}
	if _, err = NewService(answering("0"), fakeProjects{web, api}).Choose(context.Background(), request); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("an agent that cannot tell gave %v", err)
	}
	if _, err = NewService(nil, fakeProjects{web, api}).Choose(context.Background(), Request{Work: " "}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("a task without words gave %v", err)
	}
}

func TestThePromptTellsTheProjectsApart(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "README.md"), []byte("# Shop\n\nThe  storefront."), 0o600); err != nil {
		t.Fatal(err)
	}
	shop := Project{ID: "shop", Name: "shop", Path: directory, RecentTasks: []string{"WEB-41 Cart"}}
	prompt := buildPrompt(strings.Repeat("é", maximumWorkLength), []Project{shop, api})
	for _, expected := range []string{"Project 1: shop", "README: # Shop The storefront.", "Last task: WEB-41 Cart", "Project 2: api", "é…\n</task>"} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("the prompt misses %q", expected)
		}
	}
}
