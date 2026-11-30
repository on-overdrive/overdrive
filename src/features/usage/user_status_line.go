package usage

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// userStatusLineTimeout bounds the status line command of the user, which
// Claude Code would otherwise wait for.
const userStatusLineTimeout = 2 * time.Second

// HookMarker is part of the status line command Overdrive declares, so it
// never runs itself as the user's command.
const HookMarker = " hook statusLine"

// RunUserStatusLine runs the status line command the user configured in
// ~/.claude/settings.json with the same input, so Overdrive keeps it on
// screen. It returns false when the user has none.
func RunUserStatusLine(payload []byte) (string, bool) {
	command := userStatusLineCommand()
	if command == "" || strings.Contains(command, HookMarker) {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), userStatusLineTimeout)
	defer cancel()

	shell := exec.CommandContext(ctx, executablelookup.DefaultShell(), "-c", command)
	shell.Stdin = bytes.NewReader(payload)
	shell.Stderr = nil
	process.HideConsoleWindow(shell)
	output, err := shell.Output()
	if err != nil {
		return "", false
	}
	return strings.TrimRight(string(output), "\n"), true
}

func userStatusLineCommand() string {
	configurationDirectory := os.Getenv("CLAUDE_CONFIG_DIR")
	if configurationDirectory == "" {
		homeDirectory, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		configurationDirectory = filepath.Join(homeDirectory, ".claude")
	}
	content, err := os.ReadFile(filepath.Join(configurationDirectory, "settings.json"))
	if err != nil {
		return ""
	}
	var settings struct {
		StatusLine struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		} `json:"statusLine"`
	}
	if json.Unmarshal(content, &settings) != nil || settings.StatusLine.Type != "command" {
		return ""
	}
	return settings.StatusLine.Command
}
