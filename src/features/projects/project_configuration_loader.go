package projects

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/domain"
	"go.yaml.in/yaml/v3"
)

// LoadConfiguration reads overdrive.yaml at the root of a repository. A
// missing file gives the default configuration.
func LoadConfiguration(repositoryPath string) (domain.ProjectConfiguration, error) {
	path := filepath.Join(repositoryPath, domain.ProjectConfigurationFileName)
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.ProjectConfiguration{}, nil
	}
	if err != nil {
		return domain.ProjectConfiguration{}, fmt.Errorf("reading %s: %w", path, err)
	}

	var configuration domain.ProjectConfiguration
	if err := yaml.Unmarshal(content, &configuration); err != nil {
		return domain.ProjectConfiguration{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	return configuration, nil
}
