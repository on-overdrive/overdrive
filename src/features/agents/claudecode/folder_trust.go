package claudecode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const globalConfigurationName = ".claude.json"

// globalConfigurationFile is the file where Claude Code keeps, among other
// things, the folders the user trusts: .claude.json in CLAUDE_CONFIG_DIR, or
// in the home folder.
func globalConfigurationFile() string {
	if configurationDirectory := os.Getenv("CLAUDE_CONFIG_DIR"); configurationDirectory != "" {
		return filepath.Join(configurationDirectory, globalConfigurationName)
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, globalConfigurationName)
}

// TrustFolder records that the user trusts a folder, so Claude Code starts
// there without asking first. It is meant for the folders Overdrive makes
// itself, such as the homes of the bots, whose question no chat can answer.
// The rest of the file is kept as it is.
//
// Every account of Claude Code keeps its own list: accountDirectories are the
// configuration folders of the accounts besides the one Claude Code uses on
// its own, and a failure with one does not keep the others from the folder.
func TrustFolder(folder string, accountDirectories ...string) error {
	result := trustFolderIn(globalConfigurationFile(), folder)
	for _, directory := range accountDirectories {
		result = errors.Join(result, trustFolderIn(filepath.Join(directory, globalConfigurationName), folder))
	}
	return result
}

// trustFolderIn records the trust in one configuration file.
func trustFolderIn(path string, folder string) error {
	content, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reading the configuration of Claude Code: %w", err)
	}
	configuration := map[string]any{}
	if len(bytes.TrimSpace(content)) > 0 {
		decoder := json.NewDecoder(bytes.NewReader(content))
		// Numbers stay as written, large identifiers and times included.
		decoder.UseNumber()
		if err := decoder.Decode(&configuration); err != nil {
			return fmt.Errorf("reading the configuration of Claude Code: %w", err)
		}
	}
	projects, _ := configuration["projects"].(map[string]any)
	if projects == nil {
		projects = map[string]any{}
	}
	// Claude Code names the folders with slashes, on Windows too: it would not
	// recognise one written with backslashes, and would ask.
	folder = filepath.ToSlash(folder)
	project, _ := projects[folder].(map[string]any)
	if project == nil {
		project = map[string]any{}
	}
	if accepted, _ := project["hasTrustDialogAccepted"].(bool); accepted {
		return nil
	}
	project["hasTrustDialogAccepted"] = true
	projects[folder] = project
	configuration["projects"] = projects
	updated, err := json.MarshalIndent(configuration, "", "  ")
	if err != nil {
		return err
	}
	// A whole new file replaces the old one, so Claude Code never reads half
	// of it.
	temporary := path + ".overdrive"
	if err := os.WriteFile(temporary, append(updated, '\n'), 0o600); err != nil {
		return fmt.Errorf("writing the configuration of Claude Code: %w", err)
	}
	if err := os.Rename(temporary, path); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("writing the configuration of Claude Code: %w", err)
	}
	return nil
}
