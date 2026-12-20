package agents

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// optionsSettingKeyPrefix stores the options of each agent under its identifier.
const optionsSettingKeyPrefix = "agents.options."

// Mode is a way to run an agent, such as asking before each edit or never.
type Mode struct {
	Identifier  string   `json:"identifier"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Arguments   []string `json:"arguments"`
	// Dangerous marks a mode that lets the agent act without asking.
	Dangerous bool `json:"dangerous"`
}

// Flag is a command line option of an agent, suggested as the user types.
type Flag struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Value names what the flag expects, empty for a switch.
	Value string `json:"value"`
}

// Catalog is what can be chosen for an agent: its modes, models and flags.
// The first mode is the default one.
type Catalog struct {
	Modes     []Mode   `json:"modes"`
	ModelFlag string   `json:"modelFlag"`
	Models    []string `json:"models"`
	// Efforts are the levels of thinking to choose from, the lowest first;
	// none for an agent that cannot be told. EffortArguments set one, in place
	// of EffortPlaceholder.
	Efforts         []string `json:"efforts"`
	EffortArguments []string `json:"effortArguments"`
	// AnswersQuestions tells an agent that can answer one question without a
	// terminal, as the triage of changes asks; the service fills it.
	AnswersQuestions bool   `json:"answersQuestions"`
	Flags            []Flag `json:"flags"`
	// Sandboxable tells an agent that Overdrive can confine to its worktree
	// on this system.
	Sandboxable bool `json:"sandboxable"`
	// SandboxConfinesAgent tells that the sandbox holds the whole agent, not
	// only its commands, but limits only where it writes: neither what it
	// reads nor the network.
	SandboxConfinesAgent bool `json:"sandboxConfinesAgent"`
}

// CatalogProvider is a provider with options the user can choose.
type CatalogProvider interface {
	Catalog() Catalog
}

// Options are the choices of the user for an agent.
type Options struct {
	Mode  string `json:"mode"`
	Model string `json:"model"`
	// ExtraArguments are more flags, written as on a command line.
	ExtraArguments string `json:"extraArguments"`
	// Sandboxed confines what the agent runs to its worktree, whatever the
	// mode, when the agent can be.
	Sandboxed bool `json:"sandboxed"`
	// Work holds the model and effort of each kind of work the agent does
	// apart from that of the user, such as a schedule.
	Work map[domain.AgentWork]WorkOptions `json:"work,omitempty"`
}

// EffortPlaceholder stands for the effort in the arguments that set it.
const EffortPlaceholder = "{effort}"

// WorkOptions are the model and the effort of a kind of work; an empty one
// keeps what the agent uses for the user.
type WorkOptions struct {
	Model  string `json:"model"`
	Effort string `json:"effort"`
}

// choosing returns the options with another model or effort for a kind of work.
func (options Options) choosing(work domain.AgentWork, chosen WorkOptions) Options {
	options.Work = maps.Clone(options.Work)
	if options.Work == nil {
		options.Work = map[domain.AgentWork]WorkOptions{}
	}
	options.Work[work] = WorkOptions{
		Model:  cmp.Or(chosen.Model, options.Work[work].Model),
		Effort: cmp.Or(chosen.Effort, options.Work[work].Effort),
	}
	return options
}

// modeOf is the mode an agent starts in: the one chosen for it, else the one
// of its options, else the default one; empty for an agent without modes.
func (catalog Catalog) modeOf(options Options, chosen string) string {
	for _, identifier := range []string{chosen, options.Mode} {
		if slices.ContainsFunc(catalog.Modes, func(mode Mode) bool { return mode.Identifier == identifier }) {
			return identifier
		}
	}
	if len(catalog.Modes) == 0 {
		return ""
	}
	return catalog.Modes[0].Identifier
}

// EffortArgumentsFor are the arguments that set an effort; none for an effort
// the agent does not know.
func (catalog Catalog) EffortArgumentsFor(effort string) []string {
	if !slices.Contains(catalog.Efforts, effort) {
		return nil
	}
	arguments := make([]string, len(catalog.EffortArguments))
	for index, argument := range catalog.EffortArguments {
		arguments[index] = strings.ReplaceAll(argument, EffortPlaceholder, effort)
	}
	return arguments
}

// Arguments turns options into command line arguments, for a kind of work.
func (catalog Catalog) Arguments(options Options, work domain.AgentWork) ([]string, error) {
	chosen := options.Work[work]
	arguments := []string{}
	for _, mode := range catalog.Modes {
		if mode.Identifier == options.Mode {
			arguments = append(arguments, mode.Arguments...)
		}
	}
	model := strings.TrimSpace(options.Model)
	if own := strings.TrimSpace(chosen.Model); own != "" {
		model = own
	}
	if model != "" && catalog.ModelFlag != "" {
		arguments = append(arguments, catalog.ModelFlag, model)
	}
	extra, err := SplitArguments(options.ExtraArguments)
	if err != nil {
		return nil, err
	}
	// The last effort given wins over one among the extra flags.
	return append(append(arguments, extra...), catalog.EffortArgumentsFor(chosen.Effort)...), nil
}

// SplitArguments splits a command line into arguments, keeping quoted text
// together as a shell does.
func SplitArguments(line string) ([]string, error) {
	arguments := []string{}
	var current strings.Builder
	inArgument, quote := false, rune(0)
	for _, character := range line {
		switch {
		case quote != 0 && character == quote:
			quote = 0
		case quote != 0:
			current.WriteRune(character)
		case character == '"' || character == '\'':
			quote, inArgument = character, true
		case character == ' ' || character == '\t' || character == '\n':
			if inArgument {
				arguments = append(arguments, current.String())
				current.Reset()
				inArgument = false
			}
		default:
			current.WriteRune(character)
			inArgument = true
		}
	}
	if quote != 0 {
		return nil, failures.New(failures.KindInvalidInput, "close the quote in the extra flags")
	}
	if inArgument {
		arguments = append(arguments, current.String())
	}
	return arguments, nil
}

func loadOptions(settings SettingsStore, identifier string) Options {
	value, found, err := settings.Get(optionsSettingKeyPrefix + identifier)
	options := Options{}
	if err == nil && found {
		_ = json.Unmarshal([]byte(value), &options)
	}
	return options
}
