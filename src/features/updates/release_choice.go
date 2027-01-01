package updates

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// releasesPageSize is how many recent releases are read to find the one to
// offer, the most GitHub lists at once: the prereleases of the development
// channel share the list with the stable releases.
const releasesPageSize = 100

// releaseChoiceTransport answers the request for the latest release with the
// newest release of the channel published long enough ago, so the GitHub
// provider of the updater offers it instead. When the user chose a version,
// it answers with that one, whatever its channel and its age. On the stable
// channel without a minimum age, requests pass unchanged.
type releaseChoiceTransport struct {
	base          http.RoundTripper
	minimumAge    func() time.Duration
	channel       func() Channel
	chosenVersion func() string
	now           func() time.Time
}

func (transport releaseChoiceTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if !strings.HasSuffix(request.URL.Path, "/releases/latest") {
		return transport.base.RoundTrip(request)
	}
	minimumAge, channel := transport.minimumAge(), transport.channel()
	chosen := ""
	if transport.chosenVersion != nil {
		chosen = transport.chosenVersion()
	}
	isOffered := func(release listedRelease) bool {
		return release.isOffered(channel, minimumAge, transport.now())
	}
	if chosen != "" {
		isOffered = func(release listedRelease) bool {
			return !release.Draft && compareVersions(release.TagName, chosen) == 0
		}
	} else if minimumAge <= 0 && channel == ChannelStable {
		return transport.base.RoundTrip(request)
	}

	listRequest := request.Clone(request.Context())
	listRequest.URL.Path = strings.TrimSuffix(request.URL.Path, "/latest")
	listRequest.URL.RawPath = ""
	listRequest.URL.RawQuery = "per_page=" + strconv.Itoa(releasesPageSize)
	response, err := transport.base.RoundTrip(listRequest)
	if err != nil || response.StatusCode != http.StatusOK {
		return response, err
	}
	defer func() { _ = response.Body.Close() }()

	release, err := newestRelease(response.Body, isOffered)
	if err != nil {
		return nil, err
	}
	answer := &http.Response{
		Status:     "200 OK",
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(release)),
		Request:    request,
	}
	if release == nil {
		// The provider reads a missing release as up to date.
		answer.Status, answer.StatusCode = "404 Not Found", http.StatusNotFound
		answer.Body = io.NopCloser(bytes.NewReader(nil))
	}
	return answer, nil
}

// listedRelease is what decides whether a release of the list is offered.
type listedRelease struct {
	TagName     string    `json:"tag_name"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
}

func (release listedRelease) isOffered(channel Channel, minimumAge time.Duration, now time.Time) bool {
	if release.Draft || release.PublishedAt.IsZero() {
		return false
	}
	if release.Prerelease && channel != ChannelDevelopment {
		return false
	}
	return minimumAge <= 0 || !release.PublishedAt.After(now.Add(-minimumAge))
}

// newestRelease finds the offered release with the highest version: a fix of
// the stable version can be published after a prerelease of the next one. It
// returns it as GitHub described it, or nil when none is offered.
func newestRelease(list io.Reader, isOffered func(listedRelease) bool) ([]byte, error) {
	var releases []json.RawMessage
	if err := json.NewDecoder(list).Decode(&releases); err != nil {
		return nil, fmt.Errorf("github: decode releases list: %w", err)
	}
	var newest json.RawMessage
	var newestTag string
	for _, raw := range releases {
		var release listedRelease
		if err := json.Unmarshal(raw, &release); err != nil {
			return nil, errors.New("github: decode a release of the list")
		}
		if isOffered(release) && (newest == nil || compareVersions(release.TagName, newestTag) > 0) {
			newest, newestTag = raw, release.TagName
		}
	}
	return newest, nil
}
