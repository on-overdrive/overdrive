package agents

import (
	"encoding/json"
	"strings"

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
	Flags     []Flag   `json:"flags"`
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
}

// Arguments turns options into command line arguments.
func (catalog Catalog) Arguments(options Options) ([]string, error) {
	arguments := []string{}
	for _, mode := range catalog.Modes {
		if mode.Identifier == options.Mode {
			arguments = append(arguments, mode.Arguments...)
		}
	}
	if model := strings.TrimSpace(options.Model); model != "" && catalog.ModelFlag != "" {
		arguments = append(arguments, catalog.ModelFlag, model)
	}
	extra, err := SplitArguments(options.ExtraArguments)
	if err != nil {
		return nil, err
	}
	return append(arguments, extra...), nil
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
