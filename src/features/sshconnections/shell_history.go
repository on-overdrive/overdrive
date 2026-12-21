package sshconnections

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// maximumHistorySize is how much of the end of a history file is read.
const maximumHistorySize = 8 << 20

// zshEntryPrefix is what zsh writes before a command when it keeps times,
// such as ": 1700000000:0;".
var zshEntryPrefix = regexp.MustCompile(`^: \d+:\d+;`)

// fishEntryPrefix starts a command in the history of fish.
const fishEntryPrefix = "- cmd: "

// ShellHistoryCommands returns the ssh commands the user typed in their
// shells, the latest of each shell first. Nothing else of the histories
// leaves this function, and nothing is kept.
func (service *Service) ShellHistoryCommands() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("finding the home folder: %w", err)
	}
	commands := []string{}
	for _, path := range shellHistoryFiles(home, os.Getenv) {
		content, err := readEnd(path, maximumHistorySize)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("reading the shell history %s: %w", path, err)
		}
		commands = append(commands, sshCommandsOf(content)...)
	}
	return commands, nil
}

// shellHistoryFiles returns where zsh, bash, fish and PowerShell keep their
// histories, each file once.
func shellHistoryFiles(home string, environment func(string) string) []string {
	dataDirectory := environment("XDG_DATA_HOME")
	if dataDirectory == "" {
		dataDirectory = filepath.Join(home, ".local", "share")
	}
	candidates := []string{
		environment("HISTFILE"),
		filepath.Join(home, ".zsh_history"),
		filepath.Join(home, ".bash_history"),
		filepath.Join(dataDirectory, "fish", "fish_history"),
		filepath.Join(dataDirectory, "powershell", "PSReadLine", "ConsoleHost_history.txt"),
	}
	if roaming := environment("APPDATA"); roaming != "" {
		candidates = append(candidates, filepath.Join(roaming, "Microsoft", "Windows", "PowerShell", "PSReadLine", "ConsoleHost_history.txt"))
	}
	files := []string{}
	known := map[string]bool{"": true}
	for _, candidate := range candidates {
		if !known[candidate] {
			known[candidate] = true
			files = append(files, candidate)
		}
	}
	return files
}

// sshCommandsOf returns the ssh commands of a history, the latest first.
func sshCommandsOf(history string) []string {
	commands := []string{}
	lines := strings.Split(history, "\n")
	for index := len(lines) - 1; index >= 0; index-- {
		command := strings.TrimPrefix(lines[index], fishEntryPrefix)
		command = strings.TrimSpace(zshEntryPrefix.ReplaceAllString(command, ""))
		if strings.HasPrefix(command, "ssh ") {
			commands = append(commands, command)
		}
	}
	return commands
}

// readEnd reads at most the last bytes of a file.
func readEnd(path string, maximumSize int64) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	information, err := file.Stat()
	if err != nil {
		return "", err
	}
	if information.Size() > maximumSize {
		if _, err := file.Seek(-maximumSize, io.SeekEnd); err != nil {
			return "", err
		}
	}
	content, err := io.ReadAll(io.LimitReader(file, maximumSize))
	return string(content), err
}
