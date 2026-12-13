package activity

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	// refreshInterval spaces the readings in the background, so that the work
	// of a day is kept before its branches are deleted.
	refreshInterval = 3 * time.Hour
	// firstReadingDays is how far back a source is read the first time: the
	// 53 weeks the grid shows.
	firstReadingDays = 53 * 7
	// overlapDays are read again each time: commits made elsewhere only come
	// once fetched.
	overlapDays = 7
	// repositoryTimeout bounds the reading of one repository.
	repositoryTimeout = 2 * time.Minute

	commitsSourcePrefix = "commits:"
	forgeSourcePrefix   = "pull-requests:"
	sessionSourcePrefix = "sessions:"
)

// Service lets the frontend read the activity of each day.
type Service struct {
	repository   *Repository
	projects     ProjectLister
	sessions     SessionCounter
	pullRequests PullRequestReader
	now          func() time.Time
	// reading lets one reading run at a time.
	reading sync.Mutex
}

// NewService returns the activity service.
func NewService(repository *Repository, projects ProjectLister, sessions SessionCounter, pullRequests PullRequestReader) *Service {
	return &Service{repository: repository, projects: projects, sessions: sessions, pullRequests: pullRequests, now: time.Now}
}

// History returns the days kept so far, without reading anything again.
func (service *Service) History() (History, error) {
	days, err := service.repository.Days()
	return History{Days: days, Problems: []string{}}, err
}

// Refresh reads what happened since the last time and returns every day. A
// source that cannot be read becomes a problem and keeps its known days.
func (service *Service) Refresh() (History, error) {
	service.reading.Lock()
	defer service.reading.Unlock()
	problems := append(service.readSessions(), service.readRepositories()...)
	problems = append(problems, service.readForges()...)
	history, err := service.History()
	for _, problem := range problems {
		history.Problems = append(history.Problems, problem.Error())
	}
	return history, err
}

// Watch reads the activity now and then until the context ends.
func Watch(ctx context.Context, service *Service) {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	for {
		history, err := service.Refresh()
		if err != nil {
			slog.Error("reading the daily activity", "error", err)
		}
		for _, problem := range history.Problems {
			slog.Warn("reading the daily activity", "problem", problem)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (service *Service) readSessions() []error {
	counts, err := service.sessions.SessionCounts()
	if err != nil {
		return []error{err}
	}
	bySource := map[string]dayCounter{}
	for _, count := range counts {
		if bySource[count.Source] == nil {
			bySource[count.Source] = dayCounter{}
		}
		bySource[count.Source].onDay(count.Day).Sessions += count.Count
	}
	problems := []error{}
	for source, days := range bySource {
		if err := service.repository.Keep(sessionSourcePrefix+source, days); err != nil {
			problems = append(problems, err)
		}
	}
	return problems
}

func (service *Service) readRepositories() []error {
	folders := []string{}
	for _, folder := range service.projects.ProjectFolders() {
		folders = append(folders, folder)
	}
	sort.Strings(folders)
	problems := []error{}
	read := map[string]bool{}
	for _, folder := range folders {
		// The folder of a project may be gone, or on a disk not plugged in.
		if _, err := os.Stat(folder); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := service.readRepository(folder, read); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", filepath.Base(folder), err))
		}
	}
	return problems
}

func (service *Service) readRepository(folder string, read map[string]bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), repositoryTimeout)
	defer cancel()
	identity, err := repositoryIdentity(ctx, folder)
	if err != nil {
		return err
	}
	if read[identity] {
		return nil
	}
	read[identity] = true
	source := commitsSourcePrefix + identity
	startedAt := service.now()
	since, err := service.since(source)
	if err != nil {
		return err
	}
	days, err := readCommits(ctx, folder, since)
	if err != nil {
		return err
	}
	if err := service.repository.Keep(source, days); err != nil {
		return err
	}
	return service.repository.MarkRead(source, startedAt)
}

func (service *Service) readForges() []error {
	startedAt := service.now()
	problems := []error{}
	readings := service.pullRequests.AuthoredPullRequests(func(forge string) time.Time {
		since, err := service.since(forgeSourcePrefix + forge)
		if err != nil {
			problems = append(problems, err)
		}
		return since
	})
	for _, reading := range readings {
		days := dayCounter{}
		for _, pull := range reading.PullRequests {
			if !pull.OpenedAt.IsZero() {
				days.on(pull.OpenedAt).PullRequestsOpened++
			}
			if !pull.MergedAt.IsZero() {
				days.on(pull.MergedAt).PullRequestsMerged++
			}
		}
		source := forgeSourcePrefix + reading.Forge
		err := service.repository.Keep(source, days)
		if err == nil {
			err = reading.Err
		}
		if err == nil {
			err = service.repository.MarkRead(source, startedAt)
		}
		if err != nil {
			problems = append(problems, err)
		}
	}
	return problems
}

// since is the local midnight a source is read from: every day shown the
// first time, then the last few days.
func (service *Service) since(source string) (time.Time, error) {
	readAt, err := service.repository.ReadAt(source)
	from, days := readAt, overlapDays
	if readAt.IsZero() {
		from, days = service.now(), firstReadingDays
	}
	local := from.Local()
	return time.Date(local.Year(), local.Month(), local.Day()-days, 0, 0, 0, 0, time.Local), err
}
