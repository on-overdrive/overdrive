package cli

import (
	"flag"
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestParseWeekdays(t *testing.T) {
	cases := []struct {
		value    string
		expected []int
		valid    bool
	}{
		{"mon,thu", []int{1, 4}, true},
		{"Sun, sun", []int{0}, true},
		{"monday", nil, false},
		{"", nil, false},
	}
	for _, testCase := range cases {
		weekdays, err := parseWeekdays(testCase.value)
		if (err == nil) != testCase.valid || !slices.Equal(weekdays, testCase.expected) {
			t.Errorf("parseWeekdays(%q) = %v, %v", testCase.value, weekdays, err)
		}
	}
}

func TestMatchReference(t *testing.T) {
	type entry struct{ id, name string }
	entries := []entry{{"abcd-1", "fix"}, {"abcd-2", "docs"}, {"efgh-3", "fix"}}
	cases := map[string]string{
		"abcd-2": "abcd-2",
		"docs":   "abcd-2",
		"efgh":   "efgh-3",
		"abcd":   "", // two identifiers start with it
		"fix":    "", // two names
		"efg":    "", // too short a prefix
	}
	for reference, expected := range cases {
		found, err := matchReference("entry", reference, entries,
			func(candidate entry) string { return candidate.id },
			func(candidate entry) []string { return []string{candidate.name} })
		if found.id != expected || (err == nil) != (expected != "") {
			t.Errorf("matchReference(%q) = %v, %v", reference, found, err)
		}
	}
}

func TestOnlyCommandsLeaveTheWindowClosed(t *testing.T) {
	for argument, expected := range map[string]bool{
		"task": true, "worktree-hook": true, "help": true, "--help": true,
		"hook": false, "-psn_0_12345": false,
	} {
		if IsCommand(argument) != expected {
			t.Errorf("IsCommand(%q) = %v", argument, !expected)
		}
	}
}

type fakeProjects struct{ projects []domain.Project }

func (fake fakeProjects) List() ([]domain.Project, error) { return fake.projects, nil }
func (fake fakeProjects) Add(string) (domain.Project, error) {
	return domain.Project{}, nil
}

type fakeTasks struct {
	Tasks
	tasks []domain.Task
}

func (fake fakeTasks) List() ([]domain.Task, error) { return fake.tasks, nil }

func TestNewTaskInAnotherProjectFollowsTheBranchOfTheAgentTask(t *testing.T) {
	operation := newCommands(Ports{
		Callers:  trustingCallers{},
		Projects: fakeProjects{projects: []domain.Project{{ID: "api-id", Name: "api"}, {ID: "library-id", Name: "library"}}},
		Tasks: fakeTasks{tasks: []domain.Task{
			{ID: "api-task", ProjectID: "api-id", Kind: domain.TaskKindWorktree, Title: "Rate limit", Branch: "feature/rate-limit"},
			{ID: "api-main", ProjectID: "api-id", Kind: domain.TaskKindMain, Title: "main", Branch: "main"},
		}},
	})
	cases := []struct {
		name      string
		taskID    string
		arguments []string
		branch    string
		title     string
	}{
		{"another project", "api-task", []string{"--project", "library", "--title", "Limiter"}, "feature/rate-limit", "Limiter"},
		{"titled after the branch", "api-task", []string{"--project", "library"}, "feature/rate-limit", "feature/rate-limit"},
		{"a branch of its own", "api-task", []string{"--project", "library", "--branch", "spike"}, "spike", "spike"},
		{"an existing branch", "api-task", []string{"--project", "library", "--existing-branch", "old"}, "", "old"},
		{"the same project", "api-task", []string{"--title", "Other"}, "", "Other"},
		{"from the main workspace", "api-main", []string{"--project", "library", "--title", "Limiter"}, "", "Limiter"},
		{"outside a task", "", []string{"--project", "library", "--title", "Limiter"}, "", "Limiter"},
	}
	for _, testCase := range cases {
		flags := flag.NewFlagSet("task create", flag.ContinueOnError)
		current := &call{invocation: Invocation{TaskID: testCase.taskID}, name: flags.Name(), flags: flags, remaining: testCase.arguments}
		taskFlags := declareTaskFlags(current)
		if err := current.parse(0); err != nil {
			t.Fatal(err)
		}
		request, err := operation.newTask(current, taskFlags)
		if err != nil || request.BranchName != testCase.branch || request.Title != testCase.title {
			t.Errorf("%s: request = %+v, %v; want branch %q titled %q", testCase.name, request, err, testCase.branch, testCase.title)
		}
	}
}
