package onboarding

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strconv"
	"sync"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

const completedKey = "onboarding.completed"

// maximumImportedSessions bounds the sessions a project brings along: the
// most recent ones.
const maximumImportedSessions = 50

// Service welcomes a new user.
type Service struct {
	projects Projects
	sessions Sessions
	settings Settings
	sources  []Source
	places   Places

	mutex sync.Mutex
	// found are the sessions of the latest discovery, by the key of the
	// path of their repository.
	found map[string][]FoundSession
}

// NewService returns a service reading the sessions of the sources.
func NewService(projects Projects, sessions Sessions, settings Settings, places Places, sources ...Source) *Service {
	return &Service{projects: projects, sessions: sessions, settings: settings, places: places, sources: sources}
}

// Completed tells whether the user finished or skipped the welcome.
func (service *Service) Completed() bool {
	value, found, err := service.settings.Get(completedKey)
	return err == nil && found && value == "true"
}

// Complete remembers that the user went through the welcome.
func (service *Service) Complete() error {
	return service.settings.Set(completedKey, strconv.FormatBool(true))
}

// Discover finds the folders where agents ran that are not projects yet,
// the most recently worked in first. A source that cannot be read is
// skipped.
func (service *Service) Discover() ([]Candidate, error) {
	paths, err := service.projects.Paths()
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, path := range paths {
		known[pathidentity.Key(path)] = true
	}
	sessions := []FoundSession{}
	for _, source := range service.sources {
		found, err := source()
		if err != nil {
			slog.Warn("reading the sessions of an agent", "error", err)
		}
		sessions = append(sessions, found...)
	}
	candidates, byRoot := groupByRepository(sessions, service.places, known)
	service.mutex.Lock()
	service.found = byRoot
	service.mutex.Unlock()
	return candidates, nil
}

// Import adds a folder as a project and, when asked, brings the sessions
// found there into the history of its main workspace.
func (service *Service) Import(request ImportRequest) (ImportResult, error) {
	projectID, mainTaskID, err := service.projects.Add(request.Path)
	if err != nil {
		return ImportResult{}, err
	}
	result := ImportResult{ProjectID: projectID}
	if !request.WithSessions || mainTaskID == "" {
		return result, nil
	}
	service.mutex.Lock()
	found := service.found[pathidentity.Key(request.Path)]
	service.mutex.Unlock()

	resumable := []FoundSession{}
	for _, session := range found {
		if resumableAt(session, filepath.Clean(request.Path)) {
			resumable = append(resumable, session)
		}
	}
	sort.Slice(resumable, func(first, second int) bool {
		return resumable[first].UpdatedAt.After(resumable[second].UpdatedAt)
	})
	if len(resumable) > maximumImportedSessions {
		resumable = resumable[:maximumImportedSessions]
	}
	for _, session := range resumable {
		imported, err := service.sessions.Import(mainTaskID, session.ProviderIdentifier, session.Identifier, session.StartedAt, session.UpdatedAt)
		if err != nil {
			return result, fmt.Errorf("importing the sessions of %s: %w", request.Path, err)
		}
		if imported {
			result.Sessions++
		}
	}
	return result, nil
}
