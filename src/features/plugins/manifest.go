// Package plugins loads plugins: folders holding a plugin.json manifest that
// contributes themes, custom agents, context profiles and changes to the
// interface (stylesheets, status bar items, commands and panels). From
// apiVersion 2 a plugin can also run code: a background script and panels,
// served to sandboxed frames, which reach the application only through the
// plugin API and only as far as the permissions the user granted allow.
// Plugins are copied into the plugins folder or installed from a git
// repository.
package plugins

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// SupportedAPIVersion is the latest manifest version this application reads.
const SupportedAPIVersion = 2

// declarativeAPIVersion is the first manifest version, whose plugins run no
// code and declare no permission.
const declarativeAPIVersion = 1

// ManifestFileName is the name of the manifest at the root of a plugin.
const ManifestFileName = "plugin.json"

// Manifest describes a plugin and what it contributes.
type Manifest struct {
	APIVersion  int    `json:"apiVersion"`
	Identifier  string `json:"identifier"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	// Permissions are the permissions the code of the plugin needs, such as
	// "process.run" or "network:https://api.github.com". The ones its
	// contributions imply are added to them.
	Permissions []string `json:"permissions"`
	// Main is a script relative to the plugin folder, run in the background
	// while the application is open.
	Main        string        `json:"main"`
	Contributes Contributions `json:"contributes"`

	// permissions holds the parsed Permissions.
	permissions []Permission
}

// Contributions are what a plugin adds to the application.
type Contributions struct {
	Themes []domain.Theme `json:"themes"`
	// ThemeFiles are theme JSON files relative to the plugin folder.
	ThemeFiles      []string                       `json:"themeFiles"`
	AgentProviders  []domain.CustomAgentDefinition `json:"agentProviders"`
	ContextProfiles []domain.ContextProfile        `json:"contextProfiles"`
	// Stylesheets are CSS files relative to the plugin folder, added to the
	// interface after its own styles.
	Stylesheets    []string `json:"stylesheets"`
	StatusBarItems []Action `json:"statusBarItems"`
	Commands       []Action `json:"commands"`
	// Panels are pages of the plugin shown in the side panel.
	Panels []Panel `json:"panels"`
	// Settings are changed by the user in Settings → Plugins.
	Settings []SettingDefinition `json:"settings"`

	// styles holds the content of the stylesheets, read with the manifest.
	styles []string
}

// Action is a status bar item or a command palette entry of a plugin. It
// opens a web page or runs a command of the application. With neither, it is
// handled by the code of the plugin, which receives it as an event.
type Action struct {
	Identifier string `json:"identifier"`
	Title      string `json:"title"`
	Tooltip    string `json:"tooltip"`
	// Icon names an icon of the application, such as "external" or "github".
	Icon string `json:"icon"`
	// URL is an http or https address opened in the browser.
	URL string `json:"url"`
	// Command is the identifier of a command of the application, such as
	// "settings.open".
	Command string `json:"command"`
	// Shortcut is the default keyboard shortcut of a command, such as "Mod+Alt+N".
	Shortcut string `json:"shortcut"`
}

// Panel is a page of a plugin shown in the side panel, in a sandboxed frame.
type Panel struct {
	Identifier string `json:"identifier"`
	Title      string `json:"title"`
	// Icon names an icon of the application.
	Icon string `json:"icon"`
	// Entry is an HTML file relative to the plugin folder.
	Entry string `json:"entry"`
	// Location is where the panel shows: "sidePanel", the default, or
	// "main", in the center of the window, opened from the title bar.
	Location string `json:"location"`
}

// The places a panel shows.
const (
	PanelLocationSide = "sidePanel"
	PanelLocationMain = "main"
)

// maximumStylesheetSize bounds the CSS a single stylesheet may hold.
const maximumStylesheetSize = 512 * 1024

// identifierPattern is what the identifier of an action or a panel looks
// like, so that it can name a command or a frame.
var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// HandledByCode tells that the plugin code runs the action.
func (action Action) HandledByCode() bool {
	return strings.TrimSpace(action.URL) == "" && strings.TrimSpace(action.Command) == ""
}

func (action Action) validate(kind string, runsCode bool) error {
	if strings.TrimSpace(action.Identifier) == "" || strings.TrimSpace(action.Title) == "" {
		return fmt.Errorf("every %s needs an identifier and a title", kind)
	}
	if !identifierPattern.MatchString(action.Identifier) {
		return fmt.Errorf("%s %s: the identifier may only hold letters, digits, dots, dashes and underscores", kind, action.Identifier)
	}
	hasURL := strings.TrimSpace(action.URL) != ""
	hasCommand := strings.TrimSpace(action.Command) != ""
	if hasURL && hasCommand {
		return fmt.Errorf("%s %s needs either a url or a command, not both", kind, action.Identifier)
	}
	if !hasURL && !hasCommand && !runsCode {
		return fmt.Errorf("%s %s needs a url or a command, or a main script to handle it", kind, action.Identifier)
	}
	if hasURL {
		parsed, err := url.Parse(action.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("%s %s: the url must be an http or https address", kind, action.Identifier)
		}
	}
	return nil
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
	if manifest.APIVersion < declarativeAPIVersion || manifest.APIVersion > SupportedAPIVersion {
		return manifest, fmt.Errorf("apiVersion %d is not supported, expected %d to %d",
			manifest.APIVersion, declarativeAPIVersion, SupportedAPIVersion)
	}
	if strings.TrimSpace(manifest.Identifier) == "" || strings.TrimSpace(manifest.Name) == "" {
		return manifest, fmt.Errorf("a plugin needs an identifier and a name")
	}
	if err := readCode(directory, &manifest); err != nil {
		return manifest, err
	}

	for _, relativePath := range manifest.Contributes.ThemeFiles {
		theme, err := readThemeFile(directory, relativePath)
		if err != nil {
			return manifest, err
		}
		manifest.Contributes.Themes = append(manifest.Contributes.Themes, theme)
	}
	for _, relativePath := range manifest.Contributes.Stylesheets {
		style, err := readStylesheet(directory, relativePath)
		if err != nil {
			return manifest, err
		}
		manifest.Contributes.styles = append(manifest.Contributes.styles, style)
	}
	runsCode := manifest.Main != ""
	for _, action := range manifest.Contributes.StatusBarItems {
		if err := action.validate("status bar item", runsCode); err != nil {
			return manifest, err
		}
	}
	for _, action := range manifest.Contributes.Commands {
		if err := action.validate("command", runsCode); err != nil {
			return manifest, err
		}
	}
	for _, setting := range manifest.Contributes.Settings {
		if err := setting.validate(); err != nil {
			return manifest, err
		}
	}
	for index := range manifest.Contributes.ContextProfiles {
		profile := &manifest.Contributes.ContextProfiles[index]
		profile.Identifier = manifest.Identifier + "." + profile.Identifier
	}
	return manifest, nil
}

// readCode checks what lets a plugin run code, which only a manifest of
// version 2 may declare: its permissions, its main script and its panels.
func readCode(directory string, manifest *Manifest) error {
	runsCode := len(manifest.Permissions) > 0 || manifest.Main != "" || len(manifest.Contributes.Panels) > 0
	if runsCode && manifest.APIVersion < SupportedAPIVersion {
		return fmt.Errorf("permissions, main and panels need apiVersion %d", SupportedAPIVersion)
	}
	for _, raw := range manifest.Permissions {
		permission, err := parsePermission(raw)
		if err != nil {
			return err
		}
		manifest.permissions = append(manifest.permissions, permission)
	}
	if manifest.Main != "" {
		if err := checkPluginFile(directory, manifest.Main, ".js"); err != nil {
			return fmt.Errorf("main: %w", err)
		}
	}
	for _, panel := range manifest.Contributes.Panels {
		if !identifierPattern.MatchString(panel.Identifier) || strings.TrimSpace(panel.Title) == "" {
			return fmt.Errorf("every panel needs an identifier made of letters, digits, dots, dashes and underscores, and a title")
		}
		if panel.Location != "" && panel.Location != PanelLocationSide && panel.Location != PanelLocationMain {
			return fmt.Errorf("panel %s: the location must be sidePanel or main", panel.Identifier)
		}
		if err := checkPluginFile(directory, panel.Entry, ".html"); err != nil {
			return fmt.Errorf("panel %s: %w", panel.Identifier, err)
		}
	}
	return nil
}

// checkPluginFile checks that a file of the manifest exists inside the plugin
// and has the expected extension.
func checkPluginFile(directory string, relativePath string, extension string) error {
	if !strings.EqualFold(filepath.Ext(relativePath), extension) {
		return fmt.Errorf("%q must be a %s file", relativePath, extension)
	}
	path, err := insidePlugin(directory, relativePath)
	if err != nil {
		return err
	}
	information, err := os.Stat(path)
	if err != nil || information.IsDir() {
		return fmt.Errorf("%s is missing", relativePath)
	}
	return nil
}

// insidePlugin resolves a path of the manifest, refusing one that leaves the
// plugin folder.
func insidePlugin(directory string, relativePath string) (string, error) {
	cleaned := filepath.Clean(relativePath)
	if filepath.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s must stay inside the plugin", relativePath)
	}
	return filepath.Join(directory, cleaned), nil
}

func readStylesheet(directory string, relativePath string) (string, error) {
	path, err := insidePlugin(directory, relativePath)
	if err != nil {
		return "", err
	}
	information, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("reading stylesheet %s: %w", relativePath, err)
	}
	if information.Size() > maximumStylesheetSize {
		return "", fmt.Errorf("stylesheet %s is larger than %d KiB", relativePath, maximumStylesheetSize/1024)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading stylesheet %s: %w", relativePath, err)
	}
	return string(content), nil
}

func readThemeFile(directory string, relativePath string) (domain.Theme, error) {
	path, err := insidePlugin(directory, relativePath)
	if err != nil {
		return domain.Theme{}, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return domain.Theme{}, fmt.Errorf("reading theme %s: %w", relativePath, err)
	}
	var theme domain.Theme
	if err := json.Unmarshal(content, &theme); err != nil {
		return domain.Theme{}, fmt.Errorf("parsing theme %s: %w", relativePath, err)
	}
	return theme, nil
}
