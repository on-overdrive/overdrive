// Package customcommand adapts any command line agent declared by the user
// or a plugin, such as aider or gemini.
package customcommand

import (
	"context"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
)

// SessionPlaceholder is replaced by the session identifier in a resume
// command.
const SessionPlaceholder = "{session}"

// ContextFilePlaceholder is replaced by the path of the task context file.
const ContextFilePlaceholder = "{contextFile}"

// Definition declares a custom agent.
type Definition = domain.CustomAgentDefinition

// Provider launches a custom agent. Its state comes only from the activity
// detector, since it declares no hooks.
type Provider struct {
	definition Definition
}

// New returns the provider of a definition.
func New(definition Definition) *Provider {
	if definition.Source == "" {
		definition.Source = agents.SourceSettings
	}
	return &Provider{definition: definition}
}

// Descriptor describes the custom agent.
func (provider *Provider) Descriptor() agents.Descriptor {
	return agents.Descriptor{
		Identifier:     provider.definition.Identifier,
		DisplayName:    provider.definition.DisplayName,
		Executable:     provider.definition.Command[0],
		SupportsResume: len(provider.definition.ResumeCommand) > 0 || len(provider.definition.ResumeLastCommand) > 0,
		SupportsHooks:  false,
		Source:         provider.definition.Source,
	}
}

// Launch starts the command.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	return agents.Launch{Arguments: substitute(provider.definition.Command, "", request.ContextFile)}, nil
}

// Resume continues a session with the resume command, or starts again.
func (provider *Provider) Resume(request agents.LaunchRequest, sessionIdentifier string) (agents.Launch, error) {
	switch {
	case len(provider.definition.ResumeCommand) > 0 && sessionIdentifier != "":
		return agents.Launch{
			Arguments:         substitute(provider.definition.ResumeCommand, sessionIdentifier, request.ContextFile),
			SessionIdentifier: sessionIdentifier,
		}, nil
	case len(provider.definition.ResumeLastCommand) > 0:
		return agents.Launch{Arguments: substitute(provider.definition.ResumeLastCommand, "", request.ContextFile)}, nil
	default:
		return provider.Launch(request)
	}
}

// DiscoverSession is unsupported: custom agents only resume their last
// session.
func (provider *Provider) DiscoverSession(context.Context, string, time.Time) (string, error) {
	return "", agents.ErrSessionUnknown
}

func substitute(template []string, sessionIdentifier string, contextFile string) []string {
	arguments := make([]string, 0, len(template))
	for _, argument := range template {
		argument = strings.ReplaceAll(argument, SessionPlaceholder, sessionIdentifier)
		argument = strings.ReplaceAll(argument, ContextFilePlaceholder, contextFile)
		arguments = append(arguments, argument)
	}
	return arguments
}
