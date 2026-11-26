// Package plugins loads declarative plugins: folders holding a plugin.json
// manifest that contributes themes, custom agents and context profiles. Plugins
// run no code in this version; apiVersion leaves room for a sandboxed runtime.
package plugins

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// SupportedAPIVersion is the manifest version this application reads.
const SupportedAPIVersion = 1

// ManifestFileName is the name of the manifest at the root of a plugin.
const ManifestFileName = "plugin.json"

// Manifest describes a plugin and what it contributes.
type Manifest struct {
	APIVersion  int           `json:"apiVersion"`
	Identifier  string        `json:"identifier"`
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	Description string        `json:"description"`
	Contributes Contributions `json:"contributes"`
}

// Contributions are what a plugin adds to the application.
type Contributions struct {
	Themes []domain.Theme `json:"themes"`
	// ThemeFiles are theme JSON files relative to the plugin folder.
	ThemeFiles      []string                       `json:"themeFiles"`
	AgentProviders  []domain.CustomAgentDefinition `json:"agentProviders"`
	ContextProfiles []domain.ContextProfile        `json:"contextProfiles"`
}

// readManifest reads and validates the manifest of a plugin folder, loading
// its theme files.
func readManifest(directory string) (Manifest, error) {
	content, err := os.ReadFile(filepath.Join(directory, ManifestFileName))
	if err != nil {
		return Manifest{}, fmt.Errorf("reading %s: %w", ManifestFileName, err)
	}
	var manifest Manifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("parsing %s: %w", ManifestFileName, err)
	}
	if manifest.APIVersion != SupportedAPIVersion {
		return manifest, fmt.Errorf("apiVersion %d is not supported, expected %d", manifest.APIVersion, SupportedAPIVersion)
	}
	if strings.TrimSpace(manifest.Identifier) == "" || strings.TrimSpace(manifest.Name) == "" {
		return manifest, fmt.Errorf("a plugin needs an identifier and a name")
	}

	for _, relativePath := range manifest.Contributes.ThemeFiles {
		theme, err := readThemeFile(directory, relativePath)
		if err != nil {
			return manifest, err
		}
		manifest.Contributes.Themes = append(manifest.Contributes.Themes, theme)
	}
	for index := range manifest.Contributes.ContextProfiles {
		profile := &manifest.Contributes.ContextProfiles[index]
		profile.Identifier = manifest.Identifier + "." + profile.Identifier
	}
	return manifest, nil
}

func readThemeFile(directory string, relativePath string) (domain.Theme, error) {
	cleaned := filepath.Clean(relativePath)
	if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "..") {
		return domain.Theme{}, fmt.Errorf("theme file %s must stay inside the plugin", relativePath)
	}
	content, err := os.ReadFile(filepath.Join(directory, cleaned))
	if err != nil {
		return domain.Theme{}, fmt.Errorf("reading theme %s: %w", relativePath, err)
	}
	var theme domain.Theme
	if err := json.Unmarshal(content, &theme); err != nil {
		return domain.Theme{}, fmt.Errorf("parsing theme %s: %w", relativePath, err)
	}
	return theme, nil
}
