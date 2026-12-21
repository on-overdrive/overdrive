package updates

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// listTimeout bounds the reading of the published versions.
const listTimeout = 30 * time.Second

// ErrVersionNotPublished is returned when the chosen version has no release
// for this platform.
var ErrVersionNotPublished = errors.New("updates: this version is not published")

// PublishedVersion is a release the user can choose to install.
type PublishedVersion struct {
	Version string `json:"version"`
	// PublishedAt is an RFC 3339 date.
	PublishedAt string `json:"publishedAt"`
	// Prerelease marks a version of the development channel.
	Prerelease bool `json:"prerelease"`
}

// VersionSource lists the published releases, newest first.
type VersionSource interface {
	Versions(ctx context.Context) ([]PublishedVersion, error)
}

// UseVersions connects the service to the list of the published releases. It
// is a package function so it does not cross the Wails bridge.
func UseVersions(service *Service, source VersionSource) {
	service.mutex.Lock()
	service.versions = source
	service.mutex.Unlock()
}

// ChosenVersionOf is the version the check under way looks for, empty when it
// looks for the newest one. It is a package function so it does not cross the
// Wails bridge.
func ChosenVersionOf(service *Service) string {
	service.mutex.RLock()
	defer service.mutex.RUnlock()
	return service.chosenVersion
}

// Versions lists the versions that can be installed instead of the running
// one, newest first: the releases of the channel, older ones included,
// whatever their age.
func (service *Service) Versions() ([]PublishedVersion, error) {
	service.mutex.RLock()
	source := service.versions
	service.mutex.RUnlock()

	if source == nil {
		return nil, ErrNotConfigured
	}
	listContext, cancel := context.WithTimeout(context.Background(), listTimeout)
	defer cancel()
	published, err := source.Versions(listContext)
	if err != nil {
		return nil, fmt.Errorf("list the versions: %w", err)
	}

	channel, current := service.Channel(), service.CurrentVersion()
	versions := make([]PublishedVersion, 0, len(published))
	for _, version := range published {
		if version.Prerelease && channel != ChannelDevelopment {
			continue
		}
		if compareVersions(version.Version, current) == 0 {
			continue
		}
		versions = append(versions, version)
	}
	return versions, nil
}

// CheckVersion offers the chosen version, older than the running one or not,
// as Check offers the newest: Install then installs it.
func (service *Service) CheckVersion(version string) (Status, error) {
	version = strings.TrimPrefix(strings.TrimSpace(version), releaseTagStart)
	if !isReleaseVersion(version) {
		return Status{}, fmt.Errorf("%q is not a version", version)
	}
	status, err := service.check(version)
	if err == nil && status.Release == nil && !isInstalling(updater.State(status.State)) {
		return Status{}, fmt.Errorf("%w: %s", ErrVersionNotPublished, version)
	}
	return status, err
}

// sortedNewestFirst orders versions from the highest to the lowest.
func sortedNewestFirst(versions []PublishedVersion) []PublishedVersion {
	slices.SortStableFunc(versions, func(left, right PublishedVersion) int {
		return compareVersions(right.Version, left.Version)
	})
	return versions
}
