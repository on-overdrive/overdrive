package agents

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// configurationFilePermissions are those of a configuration file created
// before it opens in an editor.
const (
	configurationFilePermissions      = 0o644
	configurationDirectoryPermissions = 0o755
)

// ConfigurationFile is a file of the user's own configuration of an agent,
// such as the CLAUDE.md or settings.json of Claude Code, that the user edits
// in an editor.
type ConfigurationFile struct {
	// Name is the file name shown to the user.
	Name string `json:"name"`
	// Description tells what the file configures.
	Description string `json:"description"`
	Path        string `json:"path"`
	// Exists is false until the file is first opened.
	Exists bool `json:"exists"`
	// initialContent fills the file when Overdrive creates it.
	initialContent string
}

// NewConfigurationFile describes a configuration file, created with the given
// content when the user first opens it.
func NewConfigurationFile(name string, description string, path string, initialContent string) ConfigurationFile {
	return ConfigurationFile{Name: name, Description: description, Path: path, initialContent: initialContent}
}

// ConfigurationProvider is implemented by agents whose own configuration
// files the settings can open.
type ConfigurationProvider interface {
	ConfigurationFiles() []ConfigurationFile
}

// ConfigurationFiles returns the configuration files of each agent that has
// some, telling which exist already.
func (service *Service) ConfigurationFiles() map[string][]ConfigurationFile {
	files := map[string][]ConfigurationFile{}
	for _, available := range service.registry.List() {
		provider, err := service.registry.Find(available.Identifier)
		if err != nil {
			continue
		}
		withFiles, ok := provider.(ConfigurationProvider)
		if !ok {
			continue
		}
		listed := withFiles.ConfigurationFiles()
		for index := range listed {
			_, err := os.Stat(listed[index].Path)
			listed[index].Exists = err == nil
		}
		files[available.Identifier] = listed
	}
	return files
}

// PrepareConfigurationFile creates a configuration file of an agent when it
// does not exist yet, so that an editor can open it, and returns its path.
// Only a file the agent lists can be prepared.
func (service *Service) PrepareConfigurationFile(identifier string, path string) (string, error) {
	for _, file := range service.ConfigurationFiles()[identifier] {
		if file.Path != path {
			continue
		}
		if file.Exists {
			return path, nil
		}
		if err := createConfigurationFile(file); err != nil {
			return "", err
		}
		return path, nil
	}
	return "", failures.New(failures.KindInvalidInput, path+" is not a configuration file of "+identifier)
}

func createConfigurationFile(file ConfigurationFile) error {
	if err := os.MkdirAll(filepath.Dir(file.Path), configurationDirectoryPermissions); err != nil {
		return fmt.Errorf("could not create the folder of %s: %w", file.Name, err)
	}
	// O_EXCL keeps a file the agent wrote meanwhile.
	handle, err := os.OpenFile(file.Path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, configurationFilePermissions)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("could not create %s: %w", file.Name, err)
	}
	_, writeErr := handle.WriteString(file.initialContent)
	if err := errors.Join(writeErr, handle.Close()); err != nil {
		return fmt.Errorf("could not write %s: %w", file.Name, err)
	}
	return nil
}
