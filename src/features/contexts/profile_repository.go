package contexts

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

//go:embed builtin_profiles/*.md
var builtInProfileFiles embed.FS

const profileExtension = ".md"

// ProfileRepository reads the built-in profiles, the user profiles stored as
// Markdown files and the profiles contributed by plugins.
type ProfileRepository struct {
	directory string

	mutex          sync.RWMutex
	pluginProfiles map[string][]domain.ContextProfile
}

// NewProfileRepository returns a repository of the profiles in directory.
func NewProfileRepository(directory string) *ProfileRepository {
	return &ProfileRepository{directory: directory, pluginProfiles: map[string][]domain.ContextProfile{}}
}

// List returns every profile: built-in, then user, then plugin ones.
func (repository *ProfileRepository) List() ([]domain.ContextProfile, error) {
	profiles := readProfiles(builtInProfileFiles, "builtin_profiles", domain.ContextProfileSourceBuiltIn)

	userFiles := os.DirFS(repository.directory)
	profiles = append(profiles, readProfiles(userFiles, ".", domain.ContextProfileSourceUser)...)

	repository.mutex.RLock()
	sources := make([]string, 0, len(repository.pluginProfiles))
	for source := range repository.pluginProfiles {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	for _, source := range sources {
		profiles = append(profiles, repository.pluginProfiles[source]...)
	}
	repository.mutex.RUnlock()

	return profiles, nil
}

// Find returns the profile with the identifier.
func (repository *ProfileRepository) Find(identifier string) (domain.ContextProfile, error) {
	profiles, err := repository.List()
	if err != nil {
		return domain.ContextProfile{}, err
	}
	for _, profile := range profiles {
		if profile.Identifier == identifier {
			return profile, nil
		}
	}
	return domain.ContextProfile{}, failures.New(failures.KindNotFound, "context profile "+identifier+" not found")
}

// Save writes a user profile to its Markdown file.
func (repository *ProfileRepository) Save(profile domain.ContextProfile) (domain.ContextProfile, error) {
	if strings.TrimSpace(profile.Name) == "" {
		return domain.ContextProfile{}, failures.New(failures.KindInvalidInput, "a context profile needs a name")
	}
	if profile.Identifier == "" {
		profile.Identifier = "user-" + domain.NewIdentifier()
	}
	if !validUserIdentifier(profile.Identifier) {
		return domain.ContextProfile{}, failures.New(failures.KindInvalidInput, "only user profiles can be edited")
	}
	profile.Source = domain.ContextProfileSourceUser

	content, err := formatProfileFile(profileFrontmatter{Name: profile.Name, Description: profile.Description, Files: profile.Files}, profile.Instructions)
	if err != nil {
		return domain.ContextProfile{}, err
	}
	if err := os.WriteFile(repository.userProfilePath(profile.Identifier), []byte(content), 0o600); err != nil {
		return domain.ContextProfile{}, fmt.Errorf("saving the context profile: %w", err)
	}
	return profile, nil
}

// Delete removes a user profile.
func (repository *ProfileRepository) Delete(identifier string) error {
	if !validUserIdentifier(identifier) {
		return failures.New(failures.KindInvalidInput, "only user profiles can be deleted")
	}
	err := os.Remove(repository.userProfilePath(identifier))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// SetPluginProfiles replaces the profiles contributed by a plugin.
func (repository *ProfileRepository) SetPluginProfiles(source string, profiles []domain.ContextProfile) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if len(profiles) == 0 {
		delete(repository.pluginProfiles, source)
		return
	}
	for index := range profiles {
		profiles[index].Source = domain.ContextProfileSourcePlugin
	}
	repository.pluginProfiles[source] = profiles
}

func (repository *ProfileRepository) userProfilePath(identifier string) string {
	return filepath.Join(repository.directory, identifier+profileExtension)
}

// validUserIdentifier keeps user profile identifiers to safe file names.
func validUserIdentifier(identifier string) bool {
	if !strings.HasPrefix(identifier, "user-") {
		return false
	}
	for _, character := range identifier {
		if !(character == '-' || character >= 'a' && character <= 'z' || character >= '0' && character <= '9') {
			return false
		}
	}
	return true
}

func readProfiles(files fs.FS, directory string, source domain.ContextProfileSource) []domain.ContextProfile {
	entries, err := fs.ReadDir(files, directory)
	if err != nil {
		return nil
	}
	profiles := []domain.ContextProfile{}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != profileExtension {
			continue
		}
		content, err := fs.ReadFile(files, filepath.ToSlash(filepath.Join(directory, entry.Name())))
		if err != nil {
			continue
		}
		frontmatter, instructions, err := parseProfileFile(string(content))
		if err != nil {
			continue
		}
		identifier := strings.TrimSuffix(entry.Name(), profileExtension)
		name := frontmatter.Name
		if name == "" {
			name = identifier
		}
		profiles = append(profiles, domain.ContextProfile{
			Identifier:   identifier,
			Name:         name,
			Description:  frontmatter.Description,
			Instructions: instructions,
			Files:        frontmatter.Files,
			Source:       source,
		})
	}
	sort.Slice(profiles, func(first int, second int) bool { return profiles[first].Name < profiles[second].Name })
	return profiles
}
