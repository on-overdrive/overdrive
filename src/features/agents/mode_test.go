package agents

import (
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestTheModeChosenWinsOverTheOptions(t *testing.T) {
	catalog := Catalog{Modes: []Mode{{Identifier: "default"}, {Identifier: "plan", Arguments: []string{"--plan"}}, {Identifier: "yolo", Arguments: []string{"--yolo"}}}}
	tests := map[string]struct {
		option, chosen, want string
		arguments            []string
	}{
		"nothing chosen":       {"", "", "default", []string{}},
		"the options":          {"yolo", "", "yolo", []string{"--yolo"}},
		"a choice":             {"yolo", "plan", "plan", []string{"--plan"}},
		"the default, chosen":  {"yolo", "default", "default", []string{}},
		"a mode gone since":    {"yolo", "gone", "yolo", []string{"--yolo"}},
		"an option gone since": {"gone", "", "default", []string{}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			options := Options{Mode: test.option}
			options.Mode = catalog.modeOf(options, test.chosen)
			arguments, err := catalog.Arguments(options, domain.AgentWorkUser)
			if err != nil || options.Mode != test.want || !slices.Equal(arguments, test.arguments) {
				t.Fatalf("mode = %q with %q, %v; want %q with %q", options.Mode, arguments, err, test.want, test.arguments)
			}
		})
	}
	if mode := (Catalog{}).modeOf(Options{}, "plan"); mode != "" {
		t.Fatalf("mode = %q for an agent without modes", mode)
	}
}
