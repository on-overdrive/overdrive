// Package themes loads the themes that restyle the interface and the
// terminals: bundled ones, JSON files of the user and plugin contributions.
package themes

import (
	"embed"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/gouvern-ai/gouvern-ai/src/domain"
	"github.com/gouvern-ai/gouvern-ai/src/shared/eventbus"
)

//go:embed bundled/*.json
var bundledThemeFiles embed.FS

// Theme sources.
const (
	SourceBundled = "bundled"
	SourceUser    = "user"
)

// Service lists the themes. User themes are read from their directory each
// time, so a dropped file appears after a refresh.
type Service struct {
	directory string
	publisher eventbus.Publisher

	mutex        sync.RWMutex
	pluginThemes map[string][]domain.Theme
}

// NewService returns the themes of the bundled set, the directory and the
// plugins.
func NewService(directory string, publisher eventbus.Publisher) *Service {
	return &Service{directory: directory, publisher: publisher, pluginThemes: map[string][]domain.Theme{}}
}

// List returns every valid theme, ordered by name.
func (service *Service) List() []domain.Theme {
	themes := readThemes(bundledThemeFiles, "bundled", SourceBundled)
	themes = append(themes, readThemes(os.DirFS(service.directory), ".", SourceUser)...)

	service.mutex.RLock()
	for _, contributed := range service.pluginThemes {
		themes = append(themes, contributed...)
	}
	service.mutex.RUnlock()

	sort.SliceStable(themes, func(first int, second int) bool { return themes[first].Name < themes[second].Name })
	return themes
}

// Directory returns the directory of the user themes.
func (service *Service) Directory() string {
	return service.directory
}

// SetPluginThemes replaces the themes a plugin contributes.
func (service *Service) SetPluginThemes(source string, themes []domain.Theme) {
	service.mutex.Lock()
	valid := []domain.Theme{}
	for _, theme := range themes {
		theme.Source = source
		if theme.Validate() == nil {
			valid = append(valid, theme)
		}
	}
	if len(valid) == 0 {
		delete(service.pluginThemes, source)
	} else {
		service.pluginThemes[source] = valid
	}
	service.mutex.Unlock()
	service.publisher.Publish(domain.EventThemesChanged, domain.ThemesChangedEvent{})
}

func readThemes(files fs.FS, directory string, source string) []domain.Theme {
	entries, err := fs.ReadDir(files, directory)
	if err != nil {
		return nil
	}
	themes := []domain.Theme{}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		content, err := fs.ReadFile(files, filepath.ToSlash(filepath.Join(directory, entry.Name())))
		if err != nil {
			continue
		}
		var theme domain.Theme
		if json.Unmarshal(content, &theme) != nil {
			continue
		}
		theme.Source = source
		if theme.Validate() == nil {
			themes = append(themes, theme)
		}
	}
	return themes
}
