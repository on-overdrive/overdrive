// Package applicationpaths locates the files overdrive keeps on this
// computer: the database, user themes, plugins, context profiles and the
// files generated for running agents.
package applicationpaths

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	applicationDirectoryName = "overdrive"
	privateDirectoryMode     = 0o700
	temporaryDirectoryName   = "temporary"
	// macApplicationsDirectory holds the data of the applications of macOS, in
	// the library of the user.
	macApplicationsDirectory = "Application Support"
)

// Paths holds the absolute locations of the application files.
type Paths struct {
	Root string
}

// dataDirectoryVariable names another folder for the data, such as a
// fresh one to try a first launch without touching the real data.
const dataDirectoryVariable = "OVERDRIVE_DATA_DIRECTORY"

// Resolve returns the paths under the user configuration directory, or
// under the folder OVERDRIVE_DATA_DIRECTORY names, and creates the
// directories that must exist.
func Resolve() (Paths, error) {
	if directory := os.Getenv(dataDirectoryVariable); directory != "" {
		return ResolveAt(directory)
	}
	configurationDirectory, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, fmt.Errorf("locating the configuration directory: %w", err)
	}
	return ResolveAt(filepath.Join(configurationDirectory, applicationDirectoryName))
}

// ResolveAt returns the paths under an explicit root, used by tests.
func ResolveAt(root string) (Paths, error) {
	paths := Paths{Root: root}
	for _, directory := range []string{root, paths.ThemesDirectory(), paths.PluginsDirectory(), paths.ProfilesDirectory(), paths.RuntimeDirectory()} {
		if err := os.MkdirAll(directory, privateDirectoryMode); err != nil {
			return Paths{}, fmt.Errorf("creating %s: %w", directory, err)
		}
	}
	return paths, nil
}

// DatabaseFile is the sqlite database holding projects, tasks and sessions.
func (paths Paths) DatabaseFile() string {
	return filepath.Join(paths.Root, "overdrive.db")
}

// WebSessionsDirectory holds the cookies of the windows where the user
// signs in to web applications for plugins.
func (paths Paths) WebSessionsDirectory() string {
	return filepath.Join(paths.Root, "web-sessions")
}

// ThemesDirectory holds user themes, one JSON file per theme.
func (paths Paths) ThemesDirectory() string {
	return filepath.Join(paths.Root, "themes")
}

// SoundsDirectory holds the notification sounds the user imported.
func (paths Paths) SoundsDirectory() string {
	return filepath.Join(paths.Root, "sounds")
}

// DictationModelsDirectory holds the speech recognition models downloaded
// for voice dictation.
func (paths Paths) DictationModelsDirectory() string {
	return filepath.Join(paths.Root, "dictation-models")
}

// PluginsDirectory holds plugins, one directory per plugin.
func (paths Paths) PluginsDirectory() string {
	return filepath.Join(paths.Root, "plugins")
}

// BotsDirectory holds the bots, one folder per bot with its soul and memory.
func (paths Paths) BotsDirectory() string {
	return filepath.Join(paths.Root, "bots")
}

// BlueprintsDirectory holds the copies of the git repositories that share
// workflows.
func (paths Paths) BlueprintsDirectory() string {
	return filepath.Join(paths.Root, "blueprints")
}

// TestScreenshotsDirectory holds the images the user adds to the cases they
// test, in a folder for each task.
func (paths Paths) TestScreenshotsDirectory() string {
	return filepath.Join(paths.Root, "test-screenshots")
}

// ProfilesDirectory holds context profiles, one Markdown file per profile.
func (paths Paths) ProfilesDirectory() string {
	return filepath.Join(paths.Root, "profiles")
}

// RuntimeDirectory holds files generated for running agents, such as hook
// settings.
func (paths Paths) RuntimeDirectory() string {
	return filepath.Join(paths.Root, "runtime")
}

// TerminalHostDirectory holds the link to the application that runs the
// terminals.
func (paths Paths) TerminalHostDirectory() string {
	return filepath.Join(paths.RuntimeDirectory(), "terminal-host")
}

// HandoverFile holds what the application knows of the agents it leaves
// running while it restarts.
func (paths Paths) HandoverFile() string {
	return filepath.Join(paths.RuntimeDirectory(), "handover.json")
}

// HookSpoolDirectory holds the hook reports made while nobody listened.
func (paths Paths) HookSpoolDirectory() string {
	return filepath.Join(paths.RuntimeDirectory(), "hook-spool")
}

// CommandLineConnectionFile tells the command line how to reach the running
// application.
func (paths Paths) CommandLineConnectionFile() string {
	return filepath.Join(paths.RuntimeDirectory(), "cli.json")
}

// ScriptsFile holds the user's global scripts.
func (paths Paths) ScriptsFile() string {
	return filepath.Join(paths.Root, "scripts.json")
}

// KeybindingsFile holds the user's keyboard shortcut overrides.
func (paths Paths) KeybindingsFile() string {
	return filepath.Join(paths.Root, "keybindings.json")
}

// SandboxProgramsDirectory holds the programs copied for the sandboxes of
// Windows, such as Git.
func (paths Paths) SandboxProgramsDirectory() string {
	return filepath.Join(paths.Root, "sandbox-programs")
}

// SandboxTemporaryDirectory holds the temporary folders of the commands
// Overdrive runs in a sandbox, where no agent in one may write. On macOS, the
// usual folder of the data has a space in its path, which many scripts do not
// expect in that of a temporary folder: they are beside it.
func (paths Paths) SandboxTemporaryDirectory() string {
	folder, name := filepath.Split(paths.Root)
	if folder = filepath.Clean(folder); filepath.Base(folder) == macApplicationsDirectory {
		return filepath.Join(filepath.Dir(folder), name, temporaryDirectoryName)
	}
	return filepath.Join(paths.Root, temporaryDirectoryName)
}

// GitReadsDirectory holds the configurations git reads with, in place of those
// a sandboxed agent could write.
func (paths Paths) GitReadsDirectory() string {
	return filepath.Join(paths.Root, "git-reads")
}
