package scripts

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const scriptsFileMode = 0o600

// Repository keeps the scripts in one JSON file.
type Repository struct {
	path  string
	mutex sync.Mutex
}

// NewRepository returns a repository writing to the file.
func NewRepository(path string) *Repository {
	return &Repository{path: path}
}

// List returns the scripts in their saved order.
func (repository *Repository) List() ([]Script, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	return repository.read()
}

// Save adds the script or replaces the one with its identifier.
func (repository *Repository) Save(script Script) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	scripts, err := repository.read()
	if err != nil {
		return err
	}
	replaced := false
	for index := range scripts {
		if scripts[index].ID == script.ID {
			scripts[index], replaced = script, true
		}
	}
	if !replaced {
		scripts = append(scripts, script)
	}
	return repository.write(scripts)
}

// NoteRun records when a script last started, leaving the rest as saved.
func (repository *Repository) NoteRun(id string, at time.Time) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	scripts, err := repository.read()
	if err != nil {
		return err
	}
	for index := range scripts {
		if scripts[index].ID == id {
			scripts[index].LastRunAt = &at
			return repository.write(scripts)
		}
	}
	return nil
}

// Delete removes a script; a missing script is not an error.
func (repository *Repository) Delete(id string) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	scripts, err := repository.read()
	if err != nil {
		return err
	}
	kept := scripts[:0]
	for _, script := range scripts {
		if script.ID != id {
			kept = append(kept, script)
		}
	}
	return repository.write(kept)
}

func (repository *Repository) read() ([]Script, error) {
	content, err := os.ReadFile(repository.path)
	if errors.Is(err, os.ErrNotExist) {
		return []Script{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the scripts: %w", err)
	}
	scripts := []Script{}
	if err := json.Unmarshal(content, &scripts); err != nil {
		return nil, fmt.Errorf("reading the scripts in %s: %w", repository.path, err)
	}
	return scripts, nil
}

// write replaces the file through a temporary one, so a crash never leaves
// it half written.
func (repository *Repository) write(scripts []Script) error {
	content, err := json.MarshalIndent(scripts, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding the scripts: %w", err)
	}
	temporary := repository.path + ".tmp"
	if err := os.WriteFile(temporary, content, scriptsFileMode); err != nil {
		return fmt.Errorf("saving the scripts: %w", err)
	}
	if err := os.Rename(temporary, filepath.Clean(repository.path)); err != nil {
		return fmt.Errorf("saving the scripts: %w", err)
	}
	return nil
}
