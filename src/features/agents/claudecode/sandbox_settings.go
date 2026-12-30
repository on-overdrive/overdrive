package claudecode

import (
	"slices"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

// credentialsPreset hides the usual credential folders, such as ~/.ssh and
// ~/.aws, from sandboxed commands.
const credentialsPreset = "standard"

// commandLineCommand is how agents are told to run the Overdrive command
// line. It reaches the application over the network on the loopback address,
// which the sandbox blocks, so it runs outside the sandbox: it only talks to
// Overdrive, which checks each request.
const commandLineCommand = `"$OVERDRIVE_CLI" *`

// sandboxInstructions tell the agent how to ask for what its sandbox blocks,
// which it could only give up on otherwise.
const sandboxInstructions = "## Sandbox\n\n" +
	"Your commands run in a sandbox: they write only to your working directory, its git repository, temporary folders " +
	"and package caches, and cannot read credentials. When it blocks one the work needs, such as with " +
	"`Operation not permitted`, ask the user to run it outside with the `sandbox_run` tool of the `overdrive` MCP server " +
	"or, without it, `\"$OVERDRIVE_CLI\" sandbox run --reason \"<why>\" -- <command>`. Ask for the smallest command that " +
	"does the job, and say why: the call waits for their answer. When they deny it, find another way or tell them what " +
	"is missing; do not ask for it again.\n"

type sandboxFilesystemSetting struct {
	AllowWrite []string `json:"allowWrite,omitempty"`
}

type sandboxNetworkSetting struct {
	// AllowLocalBinding lets commands listen on local ports, as development
	// servers and many tests do. Only macOS needs it.
	AllowLocalBinding bool `json:"allowLocalBinding"`
}

type sandboxCredentialsSetting struct {
	Preset string `json:"preset"`
}

type sandboxSetting struct {
	Enabled bool `json:"enabled"`
	// FailIfUnavailable stops Claude Code at startup when the sandbox cannot
	// start, rather than running every command unconfined.
	FailIfUnavailable bool `json:"failIfUnavailable"`
	// AllowUnsandboxedCommands false keeps Claude from retrying a blocked
	// command outside the sandbox, which no one would approve in a mode that
	// never asks.
	AllowUnsandboxedCommands bool                      `json:"allowUnsandboxedCommands"`
	ExcludedCommands         []string                  `json:"excludedCommands,omitempty"`
	Filesystem               sandboxFilesystemSetting  `json:"filesystem"`
	Network                  sandboxNetworkSetting     `json:"network"`
	Credentials              sandboxCredentialsSetting `json:"credentials"`
}

// sandboxSettings confine the commands Claude Code runs to the working
// directory, the temporary folders and the writable folders of the sandbox.
// They may listen on local ports, to run and test what the agent works on.
// The Overdrive command line stays usable.
func sandboxSettings(sandbox agents.Sandbox) *sandboxSetting {
	return &sandboxSetting{
		Enabled:                  true,
		FailIfUnavailable:        true,
		AllowUnsandboxedCommands: false,
		Filesystem:               sandboxFilesystemSetting{AllowWrite: slices.Concat(sandbox.WritableFolders, sandbox.CacheFolders)},
		Network:                  sandboxNetworkSetting{AllowLocalBinding: true},
		ExcludedCommands:         []string{commandLineCommand},
		Credentials:              sandboxCredentialsSetting{Preset: credentialsPreset},
	}
}
