package agents

import (
	"reflect"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestSplitArgumentsKeepsQuotedText(t *testing.T) {
	arguments, err := SplitArguments(`--allowedTools "Bash(npm test)" --add-dir '../shared lib'  --verbose`)
	expected := []string{"--allowedTools", "Bash(npm test)", "--add-dir", "../shared lib", "--verbose"}
	if err != nil || !reflect.DeepEqual(arguments, expected) {
		t.Fatalf("SplitArguments() = %q, %v", arguments, err)
	}
	if _, err := SplitArguments(`--add-dir "open`); err == nil {
		t.Fatal("an open quote was accepted")
	}
}

func TestCatalogArgumentsCombineModeModelAndExtraFlags(t *testing.T) {
	catalog := Catalog{
		Modes:     []Mode{{Identifier: "default"}, {Identifier: "plan", Arguments: []string{"--permission-mode", "plan"}}},
		ModelFlag: "--model",
	}
	arguments, err := catalog.Arguments(Options{Mode: "plan", Model: " opus ", ExtraArguments: "--verbose"}, domain.AgentWorkUser)
	expected := []string{"--permission-mode", "plan", "--model", "opus", "--verbose"}
	if err != nil || !reflect.DeepEqual(arguments, expected) {
		t.Fatalf("Arguments() = %q, %v", arguments, err)
	}
	if arguments, _ := catalog.Arguments(Options{}, domain.AgentWorkUser); len(arguments) != 0 {
		t.Fatalf("Arguments() of the defaults = %q", arguments)
	}
}

func TestCatalogArgumentsGiveAKindOfWorkItsOwnModelAndEffort(t *testing.T) {
	catalog := Catalog{
		ModelFlag: "--model", Efforts: []string{"low", "high"}, EffortArguments: []string{"--effort", EffortPlaceholder},
	}
	options := Options{Model: "opus", ExtraArguments: "--effort high", Work: map[domain.AgentWork]WorkOptions{
		domain.AgentWorkSchedule: {Model: "haiku", Effort: "low"},
		domain.AgentWorkBot:      {Effort: "unknown"},
	}}
	tests := []struct {
		name string
		work domain.AgentWork
		want []string
	}{
		{"the user", domain.AgentWorkUser, []string{"--model", "opus", "--effort", "high"}},
		{"a schedule", domain.AgentWorkSchedule, []string{"--model", "haiku", "--effort", "high", "--effort", "low"}},
		{"an unknown effort", domain.AgentWorkBot, []string{"--model", "opus", "--effort", "high"}},
		{"work without options", domain.AgentWorkReview, []string{"--model", "opus", "--effort", "high"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			arguments, err := catalog.Arguments(options, test.work)
			if err != nil || !reflect.DeepEqual(arguments, test.want) {
				t.Fatalf("Arguments() = %q, %v, want %q", arguments, err, test.want)
			}
		})
	}
}

func TestTheModelChosenForOneStartWinsOverTheOneOfItsWork(t *testing.T) {
	catalog := Catalog{
		ModelFlag: "--model", Efforts: []string{"low", "high"}, EffortArguments: []string{"--effort", EffortPlaceholder},
	}
	options := Options{Model: "opus", Work: map[domain.AgentWork]WorkOptions{domain.AgentWorkReview: {Model: "sonnet", Effort: "low"}}}
	tests := []struct {
		name   string
		work   domain.AgentWork
		chosen WorkOptions
		want   []string
	}{
		{"nothing chosen", domain.AgentWorkReview, WorkOptions{}, []string{"--model", "sonnet", "--effort", "low"}},
		{"a model", domain.AgentWorkReview, WorkOptions{Model: "haiku"}, []string{"--model", "haiku", "--effort", "low"}},
		{"an effort", domain.AgentWorkReview, WorkOptions{Effort: "high"}, []string{"--model", "sonnet", "--effort", "high"}},
		{"work without options", domain.AgentWorkUser, WorkOptions{Effort: "high"}, []string{"--model", "opus", "--effort", "high"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			arguments, err := catalog.Arguments(options.choosing(test.work, test.chosen), test.work)
			if err != nil || !reflect.DeepEqual(arguments, test.want) {
				t.Fatalf("Arguments() = %q, %v, want %q", arguments, err, test.want)
			}
		})
	}
	if options.Work[domain.AgentWorkReview].Model != "sonnet" {
		t.Fatal("the saved options changed")
	}
}
