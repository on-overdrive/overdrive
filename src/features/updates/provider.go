package updates

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// NewGitHubProvider returns the GitHub releases provider of the updater. It
// recognizes the asset names this project publishes and reports an outage
// GitHub answers with an HTML page as a readable error. It offers the newest
// release of the channel published at least minimumAge ago, or the version
// chosenVersion names when it names one, older than the running one or not.
func NewGitHubProvider(
	repository string,
	minimumAge func() time.Duration,
	channel func() Channel,
	chosenVersion func() string,
) (*GitHubProvider, error) {
	provider, err := github.New(github.Config{
		Repository:    repository,
		AssetMatcher:  matchReleaseAsset,
		ChecksumAsset: checksumAssetName,
		HTTPClient:    newProviderClient(minimumAge, channel, chosenVersion),
	})
	if err != nil {
		return nil, err
	}
	return &GitHubProvider{
		provider:      provider,
		repository:    repository,
		chosenVersion: chosenVersion,
		client:        &http.Client{Timeout: providerTimeout},
	}, nil
}

// newProviderClient returns the client that reads the releases and downloads
// them. It has no timeout of its own, which would cut a slow download short:
// the callers bound the whole operation.
func newProviderClient(minimumAge func() time.Duration, channel func() Channel, chosenVersion func() string) *http.Client {
	return &http.Client{
		Transport: releaseChoiceTransport{
			base:          stallTransport{base: http.DefaultTransport, delay: providerTimeout},
			minimumAge:    minimumAge,
			channel:       channel,
			chosenVersion: chosenVersion,
			now:           time.Now,
		},
	}
}

// checksumAssetName is the asset of every release listing the SHA-256 of
// the others, as the release workflow writes it.
const checksumAssetName = "SHA256SUMS"

// checksumAlgorithm is the digest the checksum asset lists.
const checksumAlgorithm = "sha256"

// providerTimeout bounds the reading of the list of versions, and how long
// GitHub may send nothing during a download.
const providerTimeout = 30 * time.Second

// GitHubProvider adapts the Wails GitHub provider to this project.
type GitHubProvider struct {
	provider      *github.Provider
	repository    string
	chosenVersion func() string
	client        *http.Client
	// baseURL serves the GitHub API; empty means GitHub.
	baseURL string
}

func (provider *GitHubProvider) Name() string {
	return provider.provider.Name()
}

func (provider *GitHubProvider) Check(ctx context.Context, request updater.CheckRequest) (*updater.Release, error) {
	if provider.chosenVersion != nil && provider.chosenVersion() != "" {
		// The provider only offers a version newer than the running one:
		// without one, it offers the chosen version, even an older one.
		request.CurrentVersion = ""
	}
	release, err := provider.provider.Check(ctx, request)
	if err != nil {
		return nil, readableProviderError(err)
	}
	if release != nil && !carriesDigest(release) {
		return nil, fmt.Errorf("version %s publishes no checksum for %s: it cannot be installed unverified", release.Version, release.Artifact.Filename)
	}
	return release, nil
}

// carriesDigest reports whether the release says what its archive must hash
// to. Without it the updater would install whatever it downloads.
func carriesDigest(release *updater.Release) bool {
	return release.Verification != nil && release.Verification.DigestAlgo == checksumAlgorithm && len(release.Verification.Digest) == sha256.Size
}

// Versions lists the published releases, drafts left out, newest first.
func (provider *GitHubProvider) Versions(ctx context.Context) ([]PublishedVersion, error) {
	baseURL := provider.baseURL
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	address := strings.TrimRight(baseURL, "/") + "/repos/" + provider.repository +
		"/releases?per_page=" + strconv.Itoa(releasesPageSize)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := provider.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: the release API answered HTTP %d", response.StatusCode)
	}
	var releases []listedRelease
	if err := json.NewDecoder(io.LimitReader(response.Body, maximumReleaseListSize)).Decode(&releases); err != nil {
		return nil, fmt.Errorf("github: decode releases list: %w", err)
	}
	versions := make([]PublishedVersion, 0, len(releases))
	for _, release := range releases {
		if release.Draft || release.PublishedAt.IsZero() || !isReleaseVersion(release.TagName) {
			continue
		}
		versions = append(versions, PublishedVersion{
			Version:     strings.TrimPrefix(release.TagName, releaseTagStart),
			PublishedAt: release.PublishedAt.Format(time.RFC3339),
			Prerelease:  release.Prerelease,
		})
	}
	return sortedNewestFirst(versions), nil
}

// maximumReleaseListSize bounds the list of releases read, notes included.
const maximumReleaseListSize = 16 << 20

// Download streams the release archive. A tarball, which is how Linux
// releases ship, also carries the icon and desktop entry install.sh uses; the
// updater only swaps a single entry, so the tarball is checked against its
// published checksum, then rewritten with the binary alone.
func (provider *GitHubProvider) Download(ctx context.Context, release *updater.Release, dst io.Writer, onProgress func(written, total int64)) error {
	if !strings.HasSuffix(strings.ToLower(release.Artifact.Filename), ".tar.gz") {
		return provider.provider.Download(ctx, release, dst, onProgress)
	}

	archive, err := os.CreateTemp("", "overdrive-update-*.tar.gz")
	if err != nil {
		return fmt.Errorf("buffer the update: %w", err)
	}
	defer func() { _ = os.Remove(archive.Name()) }()
	defer func() { _ = archive.Close() }()

	downloaded := sha256.New()
	if err := provider.provider.Download(ctx, release, io.MultiWriter(archive, downloaded), onProgress); err != nil {
		return err
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("read the update: %w", err)
	}
	return repackVerified(release, downloaded.Sum(nil), archive, dst)
}

// repackVerified checks the downloaded tarball against the digest the release
// publishes, then writes its binary alone to destination. The updater hashes
// what it receives, the rewritten tarball, so the release then carries the
// digest of that tarball: the published one was checked here.
func repackVerified(release *updater.Release, downloadedDigest []byte, archive io.Reader, destination io.Writer) error {
	if !carriesDigest(release) {
		return errors.New("the update publishes no checksum: it cannot be installed unverified")
	}
	if subtle.ConstantTimeCompare(downloadedDigest, release.Verification.Digest) != 1 {
		return errors.New("the downloaded update does not match its published checksum")
	}
	repacked := sha256.New()
	if err := keepArchiveEntry(archive, io.MultiWriter(destination, repacked), releaseBinaryName); err != nil {
		return err
	}
	release.Verification = &updater.Verification{DigestAlgo: checksumAlgorithm, Digest: repacked.Sum(nil)}
	return nil
}

// releaseBinaryName is the name of the executable inside a release archive.
const releaseBinaryName = "overdrive"

// keepArchiveEntry copies the regular file called name from the gzipped
// tarball source into a new gzipped tarball written to destination.
func keepArchiveEntry(source io.Reader, destination io.Writer, name string) error {
	decompressed, err := gzip.NewReader(source)
	if err != nil {
		return fmt.Errorf("read the update archive: %w", err)
	}
	defer decompressed.Close()

	compressed := gzip.NewWriter(destination)
	archive := tar.NewWriter(compressed)
	entries := tar.NewReader(decompressed)
	found := false
	for {
		header, err := entries.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("read the update archive: %w", err)
		}
		if header.Typeflag != tar.TypeReg || path.Clean(header.Name) != name {
			continue
		}
		if err := archive.WriteHeader(header); err != nil {
			return fmt.Errorf("repack the update: %w", err)
		}
		if _, err := io.Copy(archive, entries); err != nil {
			return fmt.Errorf("repack the update: %w", err)
		}
		found = true
	}
	if !found {
		return fmt.Errorf("the update archive has no %s executable", name)
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("repack the update: %w", err)
	}
	if err := compressed.Close(); err != nil {
		return fmt.Errorf("repack the update: %w", err)
	}
	return nil
}

const (
	changelogTimeout     = 15 * time.Second
	maximumChangelogSize = 1 << 20
	changelogFile        = "CHANGELOG.md"
)

// GitHubChangelog reads the changelog of the repository as it was at a
// release tag.
type GitHubChangelog struct {
	Repository string
	// BaseURL serves raw repository files; empty means GitHub.
	BaseURL string
	Client  *http.Client
}

// Changelog returns the CHANGELOG.md file of the tag.
func (source GitHubChangelog) Changelog(ctx context.Context, tag string) (string, error) {
	baseURL := source.BaseURL
	if baseURL == "" {
		baseURL = "https://raw.githubusercontent.com"
	}
	client := source.Client
	if client == nil {
		client = &http.Client{Timeout: changelogTimeout}
	}

	address := strings.TrimRight(baseURL, "/") + "/" + source.Repository + "/" + tag + "/" + changelogFile
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", fmt.Errorf("changelog: %w", err)
	}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("changelog: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("changelog: HTTP %d", response.StatusCode)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maximumChangelogSize))
	if err != nil {
		return "", fmt.Errorf("changelog: %w", err)
	}
	return string(content), nil
}

// manualInstallSuffixes are assets for people, not for the updater: a disk
// image is mounted and dragged to /Applications, which the updater cannot do.
var manualInstallSuffixes = []string{".dmg"}

// matchReleaseAsset picks the asset of the running platform, never one meant
// for a manual install.
func matchReleaseAsset(request updater.CheckRequest, assets []github.ReleaseAsset) int {
	var installable []github.ReleaseAsset
	var positions []int
	for position, asset := range assets {
		if !isManualInstall(asset.Name) {
			installable = append(installable, asset)
			positions = append(positions, position)
		}
	}
	if index := github.DefaultAssetMatcher(request, installable); index >= 0 {
		return positions[index]
	}
	return -1
}

func isManualInstall(name string) bool {
	lower := strings.ToLower(name)
	for _, suffix := range manualInstallSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

var apiStatus = regexp.MustCompile(`^github: api (\d{3}):`)

// readableProviderError replaces the HTML page GitHub sends during an outage
// with a message that fits in the update window.
func readableProviderError(err error) error {
	message := err.Error()
	lower := strings.ToLower(message)
	if !strings.Contains(lower, "<!doctype html") && !strings.Contains(lower, "<html") {
		return err
	}
	if match := apiStatus.FindStringSubmatch(message); len(match) == 2 {
		return fmt.Errorf(
			"github: the release API is unavailable right now (HTTP %s); try again in a moment",
			match[1],
		)
	}
	return fmt.Errorf("github: the release API returned an unexpected page; try again in a moment")
}
